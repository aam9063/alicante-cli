// Command cmdtree prints the visible commands of the alicante command tree,
// one per line, walking the cobra tree that internal/cli builds. Each line
// carries the invocation names of one command (its English name followed by
// every alias), so scripts/check_feature_map.sh can run the bidirectional
// half of P-14 (QA-01): if a command is in the tree, one of its names must
// be a row of the grouped index.
package main

import (
	"fmt"
	"strings"

	"github.com/aam9063/alicante-cli/internal/cli"
	"github.com/spf13/cobra"
)

func main() {
	root := cli.New("dev-probe")
	everyCommand(root, root)
}

// everyCommand walks the whole tree once and prints one line per visible
// command: its name and aliases, space separated. The root itself, hidden
// commands and nameless commands stay out.
func everyCommand(root *cobra.Command, c *cobra.Command) {
	if c != root && !c.Hidden && c.Name() != "" {
		names := append([]string{c.Name()}, c.Aliases...)
		fmt.Println(strings.Join(names, " "))
	}
	for _, sub := range c.Commands() {
		everyCommand(root, sub)
	}
}
