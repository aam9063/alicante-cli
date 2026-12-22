package app

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/aam9063/alicante-cli/internal/config"
	"github.com/aam9063/alicante-cli/internal/output"
	"github.com/aam9063/alicante-cli/schemas"
)

// This file holds the use case of the `doctor` row (OPS-03, ARRANQUE §5.1:
// «Diagnóstico: fuentes, Cl@ve, caché y esquemas»). It reads the local state
// and nothing else: it makes neither a source request nor a Cl@ve request, so
// the answer is the same offline. The only connection it can open is the
// best-effort browser stop of the stored tramitar sessions that
// `doctor --clean` runs (loopback for a local session, the configured
// ALICANTE_BROWSER_CDP endpoint for cdp), bounded by
// tramitarCleanupTimeout. What it cannot observe it reports as unchecked,
// with the way to use it.

// DoctorCheck is one line of the diagnosis.
type DoctorCheck struct {
	// ID names the check (version, runtime, config, data, cache, schemas…).
	ID string `json:"id"`
	// Status is ok, missing, error or unchecked.
	Status string `json:"status"`
	// Detail is the one-sentence answer in Spanish.
	Detail string `json:"detail"`
	// Path is the file or directory the check looked at, when it has one.
	Path string `json:"path,omitempty"`
	// Bytes is the size of the file, when the check measured one.
	Bytes *int64 `json:"bytes,omitempty"`
}

// DoctorResult is the answer of `alicante doctor`.
type DoctorResult struct {
	Version string        `json:"version"`
	GOOS    string        `json:"os"`
	GOARCH  string        `json:"arch"`
	Go      string        `json:"go"`
	Checks  []DoctorCheck `json:"checks"`
	Meta    output.Meta   `json:"-"`
}

// The statuses of a check.
const (
	DoctorOK        = "ok"
	DoctorMissing   = "missing"
	DoctorError     = "error"
	DoctorUnchecked = "unchecked"
)

// DoctorOptions selects the work of one diagnosis.
type DoctorOptions struct {
	// Clean deletes the whole tramitar sessions root before diagnosing
	// (TramitarSessionsClean).
	Clean bool
}

// Doctor diagnoses the local installation: the paths, the config, the profiles,
// the cache, the tramitar sessions and the schemas the binary carries. Cl@ve
// and the sources are named as unchecked: this command makes no source or
// Cl@ve request. `doctor --clean` is the only path that opens a connection,
// the best-effort browser stop of the stored tramitar sessions (loopback for
// local, the configured CDP endpoint for cdp).
func (a *App) Doctor() (DoctorResult, error) {
	return a.DoctorWith(DoctorOptions{})
}

// DoctorWith runs the diagnosis; with Clean it first deletes the whole
// tramitar sessions root and the tramitar-sessions check then reports how
// many sessions were removed. A clean that fails is not returned as an error:
// it is reported as a problem inside the tramitar-sessions check, so the rest
// of the diagnosis still renders (JD-A-006).
func (a *App) DoctorWith(opts DoctorOptions) (DoctorResult, error) {
	paths, err := config.ResolvePaths(nil)
	if err != nil {
		return DoctorResult{}, err
	}
	cleaned := 0
	var cleanErr error
	if opts.Clean {
		cleaned, cleanErr = a.TramitarSessionsClean()
	}
	checks := []DoctorCheck{
		{ID: "version", Status: DoctorOK, Detail: "Binario alicante-cli " + a.version},
		{ID: "runtime", Status: DoctorOK, Detail: "Compilado para " + runtime.GOOS + "/" + runtime.GOARCH + " con " + runtime.Version()},
		fileCheck("config", paths.ConfigPath, "La configuración local"),
		fileCheck("profiles", paths.ProfilesPath, "Los perfiles de cita (opcional)"),
		fileCheck("data", paths.DataPath, "La base local (índice de normativa y estado de las vigilancias)"),
		dirCheck("cache", paths.CacheDir, "La carpeta de caché de las fuentes"),
		a.configCheck(paths.ConfigPath),
		a.tramitarSessionsCheck(opts.Clean, cleaned, cleanErr),
		schemaCheck(),
		{
			ID:     "clave",
			Status: DoctorUnchecked,
			Detail: "Cl@ve no se comprueba desde aquí: el CLI nunca la consulta por su cuenta. Cuando un trámite la necesita, la respuesta trae el handoff con el enlace para identificarse.",
		},
		{
			ID:     "sources",
			Status: DoctorUnchecked,
			Detail: "Las fuentes no se consultan en el diagnóstico: no se hace red solo para decir si responden. Cada comando dice en meta.stale y meta.retrieved_at lo que sirvió y de cuándo.",
		},
	}
	return DoctorResult{
		Version: a.version,
		GOOS:    runtime.GOOS,
		GOARCH:  runtime.GOARCH,
		Go:      runtime.Version(),
		Checks:  checks,
		Meta: output.Meta{
			Source:      "doctor",
			SourceURL:   "local://alicante-cli/doctor",
			RetrievedAt: a.now().Format(time.RFC3339),
			Attribution: attribution,
		}.WithAge(a.now()),
	}, nil
}

// tramitarSessionsCheck reports the tramitar sessions stored under the app
// data dir (ARRANQUE §7.3, safeguard 7): how many session directories there
// are and the honest way to delete them all. cleaned is the number
// TramitarSessionsClean removed when Clean ran, and cleanErr is why the clean
// failed, when it did (JD-A-006): the failure is reported here as a problem so
// the rest of the diagnosis still renders.
func (a *App) tramitarSessionsCheck(clean bool, cleaned int, cleanErr error) DoctorCheck {
	check := DoctorCheck{ID: "tramitar-sessions"}
	root, err := a.tramitarSessionsRoot()
	if err != nil {
		check.Status = DoctorError
		check.Detail = "Las sesiones de tramitar no se pudieron comprobar: " + err.Error()
		return check
	}
	check.Path = root
	if clean {
		if cleanErr != nil {
			check.Status = DoctorError
			check.Detail = "Las sesiones de tramitar no se han podido borrar: " + cleanErr.Error()
			return check
		}
		switch cleaned {
		case 0:
			check.Status = DoctorMissing
			check.Detail = "No había sesiones de tramitar que borrar."
		case 1:
			check.Status = DoctorOK
			check.Detail = "Se ha borrado 1 sesión de tramitar (ficha, conexión, perfil y capturas)."
		default:
			check.Status = DoctorOK
			check.Detail = fmt.Sprintf("Se han borrado %d sesiones de tramitar (ficha, conexión, perfil y capturas).", cleaned)
		}
		return check
	}
	// Lstat, never Stat: a symlinked root is refused, never followed nor
	// counted through the link (JD-A-003).
	info, err := os.Lstat(root)
	switch {
	case os.IsNotExist(err):
		check.Status = DoctorMissing
		check.Detail = "No hay sesiones de tramitar: la carpeta de sesiones no existe todavía."
		return check
	case err != nil:
		check.Status = DoctorError
		check.Detail = "Las sesiones de tramitar no se pudieron leer: " + err.Error()
		return check
	case info.Mode()&os.ModeSymlink != 0:
		check.Status = DoctorError
		check.Detail = "Las sesiones de tramitar: la ruta es un enlace simbólico y no se sigue."
		return check
	case !info.IsDir():
		check.Status = DoctorError
		check.Detail = "Las sesiones de tramitar: la ruta existe pero no es una carpeta."
		return check
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		check.Status = DoctorError
		check.Detail = "Las sesiones de tramitar no se pudieron leer: " + err.Error()
		return check
	}
	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			count++
		}
	}
	switch count {
	case 0:
		check.Status = DoctorOK
		check.Detail = "No hay sesiones de tramitar abiertas."
	case 1:
		check.Status = DoctorOK
		check.Detail = "Hay 1 sesión de tramitar abierta: `alicante doctor --clean` la borra entera (ficha, conexión, perfil y capturas)."
	default:
		check.Status = DoctorOK
		check.Detail = fmt.Sprintf("Hay %d sesiones de tramitar abiertas: `alicante doctor --clean` las borra enteras (ficha, conexión, perfil y capturas).", count)
	}
	return check
}

// fileCheck reports whether a file exists and its size.
func fileCheck(id, path, what string) DoctorCheck {
	check := DoctorCheck{ID: id, Path: path}
	info, err := os.Stat(path)
	switch {
	case err == nil && info.IsDir():
		check.Status = DoctorError
		check.Detail = what + ": la ruta existe pero es una carpeta."
	case err == nil:
		size := info.Size()
		check.Bytes = &size
		check.Status = DoctorOK
		check.Detail = what + ": existe (" + humanBytes(size) + ")."
	case os.IsNotExist(err):
		check.Status = DoctorMissing
		check.Detail = what + ": no existe todavía; se crea cuando haga falta."
	default:
		check.Status = DoctorError
		check.Detail = what + ": no se pudo leer (" + err.Error() + ")."
	}
	return check
}

// dirCheck reports whether a directory exists.
func dirCheck(id, path, what string) DoctorCheck {
	check := DoctorCheck{ID: id, Path: path}
	info, err := os.Stat(path)
	switch {
	case err == nil && info.IsDir():
		check.Status = DoctorOK
		check.Detail = what + ": existe."
	case os.IsNotExist(err):
		check.Status = DoctorMissing
		check.Detail = what + ": no existe todavía; se crea con la primera consulta."
	default:
		check.Status = DoctorError
		check.Detail = what + ": no se pudo leer."
	}
	return check
}

// configCheck loads the configuration and counts what it carries. A missing
// file is not a failure: the compiled defaults rule.
func (a *App) configCheck(path string) DoctorCheck {
	check := DoctorCheck{ID: "config-loaded", Path: path}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		check.Status = DoctorMissing
		check.Detail = "La configuración no existe: se usan los valores por defecto (idioma es y las cachés de §7.2)."
		return check
	}
	cfg, err := config.Load(path)
	if err != nil {
		check.Status = DoctorError
		check.Detail = "La configuración no se pudo leer: " + err.Error()
		return check
	}
	check.Status = DoctorOK
	check.Detail = fmt.Sprintf("La configuración se leyó: idioma %s, %d cachés propias, %d vigilancias guardadas.", cfg.Lang, len(cfg.Cache), len(cfg.Watches))
	return check
}

// schemaCheck counts the schemas the binary carries.
func schemaCheck() DoctorCheck {
	names, err := schemas.Names()
	if err != nil {
		return DoctorCheck{ID: "schemas", Status: DoctorError, Detail: "Los esquemas embebidos no se pudieron leer: " + err.Error()}
	}
	return DoctorCheck{
		ID:     "schemas",
		Status: DoctorOK,
		Detail: fmt.Sprintf("El binario lleva %d esquemas del contrato (`alicante schema NOMBRE`).", len(names)),
	}
}

// humanBytes renders a size the way a person reads it.
func humanBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KB", "MB", "GB", "TB"}
	value := float64(n)
	for _, unit := range units {
		value /= 1024
		if value < 1024 {
			return fmt.Sprintf("%.1f %s", value, unit)
		}
	}
	return fmt.Sprintf("%.1f PB", value/1024)
}
