// Command alicante is the CLI and MCP server that gathers what the Ajuntament
// d'Alacant publishes or allows to be consulted without identifying yourself,
// normalizes it into stable JSON and serves it to people and agents.
//
// This entry point builds the command tree of UX-02: the grouped index, the
// help template and `help TEMA`. The bodies of the commands arrive with the
// following waves; each one answers through internal/errs until then.
package main

import (
	"os"

	"github.com/aam9063/alicante-cli/internal/cli"
)

// version is the build version. Release builds override it with
// -ldflags "-X main.version=<tag>".
var version = "0.1.0"

func main() {
	os.Exit(cli.Main(version, os.Args[1:], os.Stdout, os.Stderr))
}
