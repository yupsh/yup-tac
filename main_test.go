package main

import (
	"testing"

	"github.com/gloo-foo/cli/clitest"
)

func TestProgram(t *testing.T) {
	const stdin = "b\na\n"
	clitest.Check(t, program(), clitest.Files{
		"one": "b 2\na 10\na 10\nC 1\n",
		"two": "x y\n",
	}, []clitest.Case{
		{Args: []string{"one", "two"}, Stdin: stdin, Stdout: "C 1\na 10\na 10\nb 2\nx y\n"},
		{Args: []string{"-s ", "two"}, Stdin: stdin, Stdout: "y\nx\n"},
		{Stdin: stdin, Stdout: "a\nb\n"},
	})
}

func TestMain_Version(t *testing.T) { clitest.CheckMain(t, main) }
