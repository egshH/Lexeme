package main

import (
	"fmt"
	"io"
	"os"

	"github.com/egshH/Lexeme/repl"
	"github.com/egshH/Lexeme/runner"
)

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 {
		repl.Start(in, out)
		return 0
	}
	source, err := os.ReadFile(args[0])
	if err == nil {
		err = runner.Run(string(source), in, out, args)
	}
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}
