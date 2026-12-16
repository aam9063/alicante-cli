package browser

// chromeExecutable finds the Chrome or Chromium to run for the `local`
// provider. An explicit path wins; otherwise the well-known installation
// paths of the three systems and then PATH. Nothing here starts the browser:
// that is the allocator's work.
import (
	"os"
	"os/exec"
	"runtime"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// chromePaths are the well-known installation paths of Chrome and Chromium,
// per system, in the order they are probed.
var chromePaths = map[string][]string{
	"windows": {
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files\Chromium\Application\chrome.exe`,
	},
	"darwin": {
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	},
	"linux": {
		"/usr/bin/google-chrome-stable",
		"/usr/bin/google-chrome",
		"/usr/bin/chromium",
		"/usr/bin/chromium-browser",
		"/snap/bin/chromium",
	},
}

// chromePathNames are the executable names probed on PATH when no well-known
// path exists.
var chromePathNames = []string{
	"chrome", "google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
}

// chromeExecutable resolves the browser executable: the explicit path when
// one is given (a missing one is an error, not a silent fallback), then the
// well-known paths, then PATH. No browser found is browser_unavailable
// (exit code 6): the handoff still works.
func chromeExecutable(explicit string) (string, error) {
	if explicit != "" {
		if _, err := os.Stat(explicit); err != nil {
			return "", errs.Newf(errs.TypeBrowserUnavailable,
				"El navegador que has indicado no está en %s: revisa la ruta o deja que el CLI busque Chrome y Chromium.", explicit)
		}
		return explicit, nil
	}
	for _, p := range chromePaths[runtime.GOOS] {
		if fileExists(p) {
			return p, nil
		}
	}
	for _, name := range chromePathNames {
		if p, err := exec.LookPath(name); err == nil && p != "" {
			return p, nil
		}
	}
	return "", errs.New(errs.TypeBrowserUnavailable,
		"No hay Chrome ni Chromium instalado (o no se encuentra): instala Chrome, o usa el proveedor cdp con ALICANTE_BROWSER_CDP, o el handoff, que siempre funciona.")
}

// chromeAvailable reports whether a Chrome or Chromium would be found. The
// browser-tagged end-to-end test skips cleanly when it is false, instead of
// failing on a machine without a browser.
func chromeAvailable() bool {
	_, err := chromeExecutable("")
	return err == nil
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
