package evaluator

import (
	"github.com/egshH/Lexeme/object"
)

var builtins = map[string]*object.Builtin{
	"atoi": {Fn: builtinAtoi}, "itoa": {Fn: builtinItoa}, "rand": {Fn: builtinRand},
	"exists": {Fn: builtinExists}, "create": {Fn: builtinCreate}, "read": {Fn: builtinRead},
	"write": {Fn: builtinWrite}, "delete": {Fn: builtinDelete}, "rename": {Fn: builtinRename},
	"pop": arrayBuiltin("pop", func(elements []object.Object) object.Object {
		if len(elements) == 0 {
			return NULL
		}
		result := make([]object.Object, len(elements)-1)
		copy(result, elements[:len(elements)-1])
		return &object.Array{Elements: result}
	}),
	"len": {Fn: func(args ...object.Object) object.Object {
		if len(args) != 1 {
			return newError("wrong number of arguments. got=%d, want=1", len(args))
		}
		switch arg := args[0].(type) {
		case *object.String:
			return &object.Integer{Value: int64(len(arg.Value))}
		case *object.Array:
			return &object.Integer{Value: int64(len(arg.Elements))}
		default:
			return newError("argument to `len` not supported, got %s", args[0].Type())
		}
	}},
	"first": arrayBuiltin("first", func(elements []object.Object) object.Object {
		if len(elements) == 0 {
			return NULL
		}
		return elements[0]
	}),
	"last": arrayBuiltin("last", func(elements []object.Object) object.Object {
		if len(elements) == 0 {
			return NULL
		}
		return elements[len(elements)-1]
	}),
	"tail": arrayBuiltin("tail", func(elements []object.Object) object.Object {
		if len(elements) == 0 {
			return NULL
		}
		result := make([]object.Object, len(elements)-1)
		copy(result, elements[1:])
		return &object.Array{Elements: result}
	}),
	"push": {Fn: func(args ...object.Object) object.Object {
		if len(args) != 2 {
			return newError("wrong number of arguments. got=%d, want=2", len(args))
		}
		array, ok := args[0].(*object.Array)
		if !ok {
			return newError("argument to `push` must be ARRAY, got %s", args[0].Type())
		}
		result := make([]object.Object, len(array.Elements)+1)
		copy(result, array.Elements)
		result[len(array.Elements)] = args[1]
		return &object.Array{Elements: result}
	}},
}

func arrayBuiltin(name string, fn func([]object.Object) object.Object) *object.Builtin {
	return &object.Builtin{Fn: func(args ...object.Object) object.Object {
		if len(args) != 1 {
			return newError("wrong number of arguments. got=%d, want=1", len(args))
		}
		array, ok := args[0].(*object.Array)
		if !ok {
			return newError("argument to `%s` must be ARRAY, got %s", name, args[0].Type())
		}
		return fn(array.Elements)
	}}
}
