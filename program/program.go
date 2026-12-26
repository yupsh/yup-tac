// Package program describes the program yup-tac, which writes the last line first.
package program

import (
	"github.com/gloo-foo/cli"
	command "github.com/gloo-foo/cmd-tac"
)

const synopsis = `tac [OPTION]... [FILE]...

Write each FILE to standard output, last line first.
With no FILE, or when FILE is -, read standard input.`

// New returns the description of the program.
func New() cli.Program[command.Settings] {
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
