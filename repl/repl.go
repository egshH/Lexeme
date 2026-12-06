package repl

import (
	"bufio"
	"fmt"
	"io"

	"github.com/egshH/Lexeme/evaluator"
	"github.com/egshH/Lexeme/lexer"
	"github.com/egshH/Lexeme/object"
	"github.com/egshH/Lexeme/parser"
)

const prompt = ">> "

func Start(in io.Reader, out io.Writer) {
	reader := bufio.NewReader(in)
	env := object.NewEnvironment()
	env.SetInput(reader)
	env.SetOutput(out)
	env.SetArgs(nil)
	for {
		fmt.Fprint(out, prompt)
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			fmt.Fprintln(out, "input error:", err)
			return
		}
		if len(line) == 0 && err == io.EOF {
			return
		}
		p := parser.New(lexer.New(line))
		program := p.ParseProgram()
		if len(p.Errors()) != 0 {
			printParserErrors(out, p.Errors())
		} else if evaluated := evaluator.Eval(program, env); evaluated != nil {
			if evaluated.Type() == object.EXIT_OBJ {
				return
			}
			fmt.Fprintln(out, evaluated.Inspect())
		}
		if err == io.EOF {
			return
		}
	}
}

func printParserErrors(out io.Writer, errors []string) {
	io.WriteString(out, " parser errors:\n")
	for _, msg := range errors {
		fmt.Fprintln(out, "\t"+msg)
	}
}
