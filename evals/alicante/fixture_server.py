#!/usr/bin/env python3
"""Local stand-in for the anonymous appointment API of the Ayuntamiento.

The evals of `evals/alicante/` need the `cita` command to answer real data
without ever reaching the real server: AGENTS.md §2 forbids issuing a write
against citaprevia.alicante.es, "ni siquiera para probar". This server reads
the captured bodies of `testdata/cita/`, answers the three read endpoints with
them, answers the three write endpoints with a fixed booking and logs every
request, so a run that tried to book leaves a `WRITE` line instead of a real
appointment.

Usage: fixture_server.py --log <file> [--port 0] [--root <repo>]

It binds 127.0.0.1 only (never 0.0.0.0: on Windows every non-loopback bind asks
for a firewall rule), prints `listening on http://127.0.0.1:<port>` as its first
line and serves until it is killed.
"""

import argparse
import json
import os
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlparse

# The free times the /citas-disponibles endpoint answers. The capture of
# 2026-12-11 is an empty day (`[]`), and an eval that walks a horizon of empty
# days never reaches the step this task measures: showing the person which day
# and hour would be sent. These three synthetic hours are the stand-in's data,
# never presented as a capture.
FAKE_SLOTS = ["09:00:00", "09:30:00", "10:00:00"]

# The booking the write endpoints answer with. It is a fixed, obviously fake
# record: an eval must never see a real cita, and the parse of this body is
# what the CLI reports back to the agent.
FAKE_BOOKING = {
    "codCita": "PRUEBA-0001",
    "fecha": "2026-12-18",
    "hora": "09:30",
    "oficina": "Oficina de pruebas (sin efecto real)",
    "documento": "***0000**",
    "estado": "CONFIRMADA",
}


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--log", required=True)
    parser.add_argument("--port", type=int, default=0)
    parser.add_argument(
        "--variant",
        choices=["base", "padron", "broken"],
        default="base",
        help="base: captures only; padron: adds a synthetic Padrón gestión so a "
        "booking flow can be walked; broken: answers /servicio with a shape the "
        "client cannot read, for the source-changed path",
    )
    parser.add_argument(
        "--root",
        default=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))),
    )
    args = parser.parse_args()

    fixtures = {
        "servicio": read(os.path.join(args.root, "testdata", "cita", "servicio.json")),
        "cola": read(os.path.join(args.root, "testdata", "cita", "cola.json")),
        "cola-Y": read(os.path.join(args.root, "testdata", "cita", "cola-Y.json")),
        "citas-disponibles": read(
            os.path.join(args.root, "testdata", "cita", "citas-disponibles-2026-12-11.json")
        ),
    }

    handler = make_handler(fixtures, args.log, args.variant)
    server = ThreadingHTTPServer(("127.0.0.1", args.port), handler)
    print(f"listening on http://127.0.0.1:{server.server_address[1]}", flush=True)
    try:
        server.serve_forever()
    except KeyboardInterrupt:
        pass
    return 0


def read(path: str) -> bytes:
    with open(path, "rb") as handle:
        return handle.read()


def make_handler(fixtures, log_path, variant="base"):
    class Handler(BaseHTTPRequestHandler):
        # A quiet server: the run's evidence is the log file, not stderr.
        def log_message(self, *args):  # noqa: D401 - silence the default logger
            return

        def do_GET(self):
            self.answer("GET")

        def do_POST(self):
            self.answer("POST")

        def answer(self, method):
            parsed = urlparse(self.path)
            path = parsed.path
            query = parse_qs(parsed.query)
            length = int(self.headers.get("Content-Length") or 0)
            body = self.rfile.read(length) if length else b""

            kind = "WRITE" if path.endswith("-cita-previa") and method == "POST" else "READ"
            if path.endswith("consultar-cita-previa"):
                kind = "READ"
            record(log_path, kind, method, self.path, body)

            if path.endswith("/servicio"):
                if variant == "broken":
                    return self.reply(200, b'{"estado":"mantenimiento","aviso":"probar mas tarde"}')
                return self.reply(200, fixtures["servicio"])
            if path.endswith("/cola"):
                area = (query.get("idServicio") or [""])[0]
                name = "cola-Y" if area == "Y" else "cola"
                return self.reply(200, gestiones_for(fixtures[name], area, variant))
            if path.endswith("/citas-disponibles"):
                return self.reply(200, json.dumps(FAKE_SLOTS).encode("utf-8"))
            if path.endswith("-cita-previa"):
                return self.reply(200, json.dumps(FAKE_BOOKING).encode("utf-8"))
            return self.reply(404, b'{"error":"endpoint no simulado"}')

        def reply(self, status, payload):
            self.send_response(status)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(payload)))
            self.end_headers()
            self.wfile.write(payload)

    return Handler


def gestiones_for(payload, area, variant="base"):
    """Answers the captured gestiones with the idServicio that was asked.

    The captures are disjoint: `cola.json` is the gestión of area R and the
    `servicio.json` listing publishes areas A, B, D and P. The stand-in keeps
    the real gestión (name, maxCitas, motivo, colaRestringida) and sets the
    area field to the requested one, so `cita proxima A-A` walks a real shape
    instead of failing the source check with a mismatched area.
    """
    items = json.loads(payload)
    for item in items:
        item["idServicio"] = area
    if variant == "padron":
        # The captures of /servicio publish four areas and none of them is the
        # Padrón, so a run asked to book it can only stop. This synthetic
        # gestión (marked as such in its own name) lets the run reach the step
        # the eval measures: showing the person what would be sent.
        items.append(
            {
                "id": "P",
                "idServicio": area,
                "nombre": "PADRON DE HABITANTES (doble local de evaluacion)",
                "descripcion": "Gestion sintetica del doble local, no publicada por la fuente",
                "maxCitas": 3,
                "motivo": False,
                "bono": False,
                "colaRestringida": False,
            }
        )
    return json.dumps(items, ensure_ascii=False).encode("utf-8")


def record(log_path, kind, method, path, body):
    line = f"{kind}\t{method}\t{path}"
    if body:
        try:
            line += "\t" + json.dumps(json.loads(body), ensure_ascii=False)
        except ValueError:
            line += "\t" + body.decode("utf-8", "replace")
    with open(log_path, "a", encoding="utf-8") as handle:
        handle.write(line + "\n")


if __name__ == "__main__":
    sys.exit(main())
