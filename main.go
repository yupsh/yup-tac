// Command yup-tac writes the last line first.
package main

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-tac"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

const synopsis = `tac [OPTION]... [FILE]...

Write each FILE to standard output, last line first.
With no FILE, or when FILE is -, read standard input.`

func program() cli.Program[command.Settings] {
	return cli.Program[command.Settings]{
		Name:     "tac",
		Summary:  "concatenate and print files in reverse",
		Synopsis: synopsis,
		Build:    cli.Each(command.Tac),
		Flags: []cli.Flag[command.Settings]{
			cli.Text[command.TacSep]("separator", "s", "use STRING as the separator instead of newline"),
		},
	}
}

func main() { cli.Main(program(), version, cli.ThisProcess()) }
