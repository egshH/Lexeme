// Package runner executes a complete Lexeme script without REPL prompts.
package runner

import (
	"fmt"
	"io"
	"strings"

	"github.com/egshH/Lexeme/evaluator"
	"github.com/egshH/Lexeme/lexer"
	"github.com/egshH/Lexeme/object"
	"github.com/egshH/Lexeme/parser"
)

func Run(source string, in io.Reader, out io.Writer, args []string) error {
	p := parser.New(lexer.New(source))
	program := p.ParseProgram()
	if errors := p.Errors(); len(errors) != 0 {
		return fmt.Errorf("parser errors:\n\t%s", strings.Join(errors, "\n\t"))
	}
	env := object.NewEnvironment()
	env.SetInput(in)
	env.SetOutput(out)
	env.SetArgs(args)
	result := evaluator.Eval(program, env)
	if err, ok := result.(*object.Error); ok {
		return fmt.Errorf("%s", err.Inspect())
	}
	return nil
}
