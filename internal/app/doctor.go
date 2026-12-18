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
// and nothing else: it fetches no source, so the answer is the same offline and
// it never sends a request just to say whether something answers. What it
// cannot observe it reports as unchecked, with the way to use it.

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

// Doctor diagnoses the local installation: the paths, the config, the profiles,
// the cache and the schemas the binary carries. Cl@ve and the sources are named
// as unchecked: this command never touches the network.
func (a *App) Doctor() (DoctorResult, error) {
	paths, err := config.ResolvePaths(nil)
	if err != nil {
		return DoctorResult{}, err
	}
	checks := []DoctorCheck{
		{ID: "version", Status: DoctorOK, Detail: "Binario alicante-cli " + a.version},
		{ID: "runtime", Status: DoctorOK, Detail: "Compilado para " + runtime.GOOS + "/" + runtime.GOARCH + " con " + runtime.Version()},
		fileCheck("config", paths.ConfigPath, "La configuración local"),
		fileCheck("profiles", paths.ProfilesPath, "Los perfiles de cita (opcional)"),
		fileCheck("data", paths.DataPath, "La base local (índice de normativa y estado de las vigilancias)"),
		dirCheck("cache", paths.CacheDir, "La carpeta de caché de las fuentes"),
		a.configCheck(paths.ConfigPath),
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
