// Command alicante is the CLI and MCP server that gathers what the Ajuntament
// d'Alacant publishes or allows to be consulted without identifying yourself,
// normalizes it into stable JSON and serves it to people and agents.
//
// This entry point is the OPS-01 skeleton: it proves the module builds and can
// report its version. The command tree, the output contract and the MCP server
// arrive with CORE-01, UX-02 and MCP-01.
package main

import "fmt"

// version is the build version. Release builds override it with
// -ldflags "-X main.version=<tag>".
var version = "dev"

func main() {
	fmt.Printf("alicante %s\n", version)
}
