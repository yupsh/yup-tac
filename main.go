// Command yup-tac writes the last line first.
package main

import (
	"github.com/gloo-foo/cli"

	"github.com/yupsh/yup-tac/program"
)

// version is the version of the program. The release sets it with the linker flag
// -X main.version.
var version = "dev"

func main() { cli.Main(program.New(), version, cli.ThisProcess()) }
