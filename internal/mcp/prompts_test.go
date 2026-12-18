package mcp

import (
	"context"
	"testing"

	"github.com/aam9063/alicante-cli/internal/app"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file proves the prompts of ARRANQUE §9 (MCP-02 S2, S6): three MCP
// prompt templates that arm the agent's message and execute nothing — no
// data invented, no network, no promise the CLI does not keep. The exact
// rendered text is pinned, so any added sentence is a conscious edit.

// normativaPromptRendered is the exact message the normativa prompt arms
// with the argument filled.
const normativaPromptRendered = `¿Qué dice la normativa municipal de Alicante sobre terrazas?

Contesta solo con lo que el índice local de normativa contiene (lo rellena ` + "`alicante regs sync`" + `, que se ejecuta desde la CLI, nunca desde este servidor):
1. Busca el tema con la herramienta regs_search.
2. Para citar, lee los resources alicante://regs/<id> (la norma) y alicante://regs/<id>/articles/<n> (un artículo): el texto que sirven es el indexado, sin reescribir, y así se cita.
3. Cita cada afirmación con la norma (id y título) y el número de artículo. Si el índice no contiene nada sobre el tema, dilo tal cual: no inventes, no resumas ni parafrasees el texto de los artículos.`

// oposicionPromptRendered is the exact message the oposición prompt arms
// with the argument filled.
const oposicionPromptRendered = `¿Cómo va mi oposición 2025/34?

El estado y el historial que des son solo lo que este programa ha observado en las fuentes oficiales, igual que hace ` + "`alicante jobs show 2025/34`" + `:
1. Consulta la convocatoria con la herramienta job_show (y jobs_list si el identificador no encaja).
2. Presenta el estado, cada hito con su fecha y los documentos tal como llegan en la respuesta; el historial es lo observado, no lo deducido.
3. Lo que la respuesta no traiga, dilo en lugar de completarlo: no inventes plazos, publicaciones ni resultados.`

// citaPromptRendered is the exact message the cita prompt arms with the
// argument filled.
const citaPromptRendered = `Ayúdame a preparar una cita para la renovación del padrón.

Este servidor reserva y anula solo con el sí de la persona: ` + "`appointments_book`" + ` y ` + "`appointments_cancel`" + ` le preguntan por elicitation de MCP enseñando el resumen, y nunca aceptan un ` + "`confirm`" + ` del agente; si tu cliente no soporta la elicitation, la reserva o la anulación las hace ella con la CLI y ` + "`--confirm`" + `. Prepara la cita así:
1. Lista las gestiones con la herramienta appointments_services y encuentra la que encaja (usa el área si la persona la nombra).
2. Consulta los huecos con appointments_slots (un día) o appointments_next (el primer hueco).
3. Enseña a la persona los huecos que hay; si dice sí, llama a ` + "`appointments_book`" + ` (o a ` + "`appointments_cancel`" + ` para anular) y deja que la elicitation le pregunte. Si tu cliente no soporta la elicitation, dale el comando exacto ` + "`alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM --profile NOMBRE --confirm`" + ` para que lo ejecute ella.`

// getPromptText arms one prompt through the registry and answers the text of
// its first message.
func getPromptText(t *testing.T, r *Registry, name string, args map[string]string) string {
	t.Helper()
	for _, p := range r.Prompts() {
		if p.Name != name {
			continue
		}
		out, err := p.Handler(context.Background(), args)
		if err != nil {
			t.Fatalf("the prompt %s failed: %v", name, err)
		}
		if len(out.Messages) != 1 {
			t.Fatalf("the prompt %s answered %d messages, want one", name, len(out.Messages))
		}
		if out.Messages[0].Role != "user" {
			t.Errorf("the prompt %s answers role %q, want user", name, out.Messages[0].Role)
		}
		return out.Messages[0].Text
	}
	t.Fatalf("the registry serves no prompt named %s", name)
	return ""
}

// TestTheNormativaPromptArmsTheQuestionWithTheResources: the template names
// the search tool and the two resources of §9, and invents no data.
func TestTheNormativaPromptArmsTheQuestionWithTheResources(t *testing.T) {
	got := getPromptText(t, testRegistry(t), "normativa_pregunta", map[string]string{"tema": "terrazas"})
	if got != normativaPromptRendered {
		t.Errorf("the rendered prompt is not the pinned template:\ngot:\n%s\n\nwant:\n%s", got, normativaPromptRendered)
	}
}

// TestTheOposicionPromptSaysTheHistoryIsObserved (S6): the template says the
// status history is what this program observed, as OPO-02 does.
func TestTheOposicionPromptSaysTheHistoryIsObserved(t *testing.T) {
	got := getPromptText(t, testRegistry(t), "oposicion_estado", map[string]string{"convocatoria": "2025/34"})
	if got != oposicionPromptRendered {
		t.Errorf("the rendered prompt is not the pinned template:\ngot:\n%s\n\nwant:\n%s", got, oposicionPromptRendered)
	}
}

// TestTheCitaPromptSaysThePersonBooksWithConfirm (S6, owner decision
// 2026-12-18): the template says the cita writes ask the person by
// elicitation, never take a confirm from the agent, and name the CLI command
// when the client has no elicitation.
func TestTheCitaPromptSaysThePersonBooksWithConfirm(t *testing.T) {
	got := getPromptText(t, testRegistry(t), "cita_preparar", map[string]string{"gestion": "la renovación del padrón"})
	if got != citaPromptRendered {
		t.Errorf("the rendered prompt is not the pinned template:\ngot:\n%s\n\nwant:\n%s", got, citaPromptRendered)
	}
}

// TestPromptWithoutItsArgumentIsRefused: an empty or missing argument is a
// usage error, never a message with an unfilled gap or a silently dropped
// topic.
func TestPromptWithoutItsArgumentIsRefused(t *testing.T) {
	r := testRegistry(t)
	for _, p := range r.Prompts() {
		if len(p.Args) != 1 || !p.Args[0].Required {
			t.Errorf("prompt %s does not carry exactly one required argument", p.Name)
			continue
		}
		for _, args := range []map[string]string{nil, {p.Args[0].Name: "   "}} {
			_, err := p.Handler(context.Background(), args)
			if err == nil {
				t.Errorf("prompt %s rendered a message without its argument", p.Name)
			}
		}
	}
}

// TestPromptRegistrationSafeguards: a prompt carries its name, its
// description and its handler, and two prompts cannot answer the same name.
func TestPromptRegistrationSafeguards(t *testing.T) {
	r := testRegistry(t)
	prompts := r.Prompts()
	if len(prompts) != 3 {
		t.Fatalf("the registry registered %d prompts, want the three of §9", len(prompts))
	}
	names := map[string]bool{}
	for _, p := range prompts {
		if p.Name == "" || p.Description == "" || p.Handler == nil {
			t.Errorf("prompt %q is incomplete", p.Name)
		}
		for _, a := range p.Args {
			if a.Name == "" || a.Description == "" {
				t.Errorf("prompt %q carries an incomplete argument", p.Name)
			}
		}
		names[p.Name] = true
	}
	for _, want := range []string{"normativa_pregunta", "oposicion_estado", "cita_preparar"} {
		if !names[want] {
			t.Errorf("prompt %s of §9 is missing from the registry", want)
		}
	}
	if err := r.addPrompt(Prompt{Name: "normativa_pregunta", Description: "dup", Handler: func(context.Context, map[string]string) (PromptResult, error) { return PromptResult{}, nil }}); err == nil {
		t.Error("the registry accepted a duplicate prompt name")
	}
	if err := r.addPrompt(Prompt{Name: "sin handler", Description: "d"}); err == nil {
		t.Error("the registry accepted a prompt with no handler")
	}
}

// TestPromptsOverStdio drives the real server with a real SDK client over
// pipes: prompts/list answers the three templates with their arguments, and
// prompts/get renders one message per prompt with the argument filled —
// over the wire, with no argument the SDK fills in and none invented.
func TestPromptsOverStdio(t *testing.T) {
	session := serverOverPipes(t, app.New("test"))
	ctx := context.Background()

	list, err := session.ListPrompts(ctx, nil)
	if err != nil {
		t.Fatalf("prompts/list: %v", err)
	}
	if len(list.Prompts) != 3 {
		t.Fatalf("prompts/list answered %d prompts, want three", len(list.Prompts))
	}
	seen := map[string]bool{}
	for _, p := range list.Prompts {
		seen[p.Name] = true
		if p.Description == "" {
			t.Errorf("prompt %s lists no description", p.Name)
		}
		if len(p.Arguments) != 1 || !p.Arguments[0].Required {
			t.Errorf("prompt %s does not list exactly one required argument", p.Name)
		}
	}
	for _, want := range []string{"normativa_pregunta", "oposicion_estado", "cita_preparar"} {
		if !seen[want] {
			t.Errorf("prompts/list does not list %s: %v", want, seen)
		}
	}

	normativa, err := session.GetPrompt(ctx, &mcp.GetPromptParams{
		Name:      "normativa_pregunta",
		Arguments: map[string]string{"tema": "terrazas"},
	})
	if err != nil {
		t.Fatalf("prompts/get normativa_pregunta: %v", err)
	}
	if len(normativa.Messages) != 1 {
		t.Fatalf("prompts/get answered %d messages, want one", len(normativa.Messages))
	}
	if text, ok := normativa.Messages[0].Content.(*mcp.TextContent); !ok {
		t.Fatalf("the prompt message is not text: %v", normativa.Messages[0].Content)
	} else if text.Text != normativaPromptRendered {
		t.Errorf("the rendered prompt is not the pinned template:\ngot:\n%s", text.Text)
	}
	if normativa.Messages[0].Role != mcp.Role("user") {
		t.Errorf("prompt role = %q, want user", normativa.Messages[0].Role)
	}

	if _, err := session.GetPrompt(ctx, &mcp.GetPromptParams{Name: "cita_preparar", Arguments: map[string]string{"gestion": "el padrón"}}); err != nil {
		t.Fatalf("prompts/get cita_preparar: %v", err)
	}
	if _, err := session.GetPrompt(ctx, &mcp.GetPromptParams{Name: "oposicion_estado", Arguments: map[string]string{"convocatoria": "2025/34"}}); err != nil {
		t.Fatalf("prompts/get oposicion_estado: %v", err)
	}
}
