package evaluator

import (
	"fmt"
	"io"
	"strings"

	"github.com/egshH/Lexeme/object"
)

// Session builtins capture the interpreter's streams, rather than global stdin/stdout.
func sessionBuiltin(name string, env *object.Environment) *object.Builtin {
	switch name {
	case "print", "println", "exit":
		return &object.Builtin{Fn: func(args ...object.Object) object.Object {
			for _, arg := range args {
				fmt.Fprint(env.Output(), arg.Inspect())
			}
			if name == "println" {
				fmt.Fprintln(env.Output())
			}
			if name == "exit" {
				return &object.Exit{}
			}
			return NULL
		}}
	case "scanln":
		return &object.Builtin{Fn: func(args ...object.Object) object.Object {
			if len(args) != 0 {
				return newError("wrong number of arguments. got=%d, want=0", len(args))
			}
			line, err := env.Input().ReadString('\n')
			if err != nil && (err != io.EOF || len(line) == 0) {
				return newError("unable to scan input: %s", err)
			}
			return &object.String{Value: strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")}
		}}
	case "args":
		return &object.Builtin{Fn: func(args ...object.Object) object.Object {
			if len(args) != 0 {
				return newError("wrong number of arguments. got=%d, want=0", len(args))
			}
			values := []object.Object{}
			for _, arg := range env.Args() {
				values = append(values, &object.String{Value: arg})
			}
			return &object.Array{Elements: values}
		}}
	}
	return nil
}
