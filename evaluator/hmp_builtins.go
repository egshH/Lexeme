package evaluator

import (
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/egshH/Lexeme/object"
)

func builtinAtoi(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}
	integ, ok := args[0].(*object.String)
	if !ok {
		return newError("argument to 'atoi' must be STRING, got %s", args[0].Type())
	}
	n, err := strconv.ParseInt(integ.Value, 10, 64)
	if err != nil {
		return newError("unable to parse string %s", integ.Value)
	}
	return &object.Integer{Value: n}
}

func builtinItoa(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}
	integer, ok := args[0].(*object.Integer)
	if !ok {
		return newError("argument to 'itoa' must be INTEGER, got %s", args[0].Type())
	}
	return &object.String{Value: string(rune(integer.Value))}
}

func builtinRand(args ...object.Object) object.Object {
	if len(args) != 2 {
		return newError("wrong number of arguments. got=%d, want=2", len(args))
	}
	if args[0].Type() != object.INTEGER_OBJ || args[1].Type() != object.INTEGER_OBJ {
		return newError("both argument to 'rand' must be INTEGER, got %s", args[0].Type())
	}
	min := args[0].(*object.Integer).Value
	max := args[1].(*object.Integer).Value

	if max <= min {
		return newError("rand requires min < max")
	}
	// Unsigned subtraction supports the full int64 interval without overflow.
	width := uint64(max) - uint64(min)
	res := int64(uint64(min) + rand.Uint64N(width))
	return &object.Integer{Value: res}
}

func builtinExists(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}

	if args[0].Type() != object.STRING_OBJ {
		return newError("argument to 'exists' must be STRING, got %s", args[0].Type())
	}

	name := args[0].(*object.String)
	_, err := os.Stat(name.Value)
	return booleanObject(err == nil)
}

func builtinCreate(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}

	if args[0].Type() != object.STRING_OBJ {
		return newError("argument to 'create' must be STRING, got %s", args[0].Type())
	}

	name := args[0].(*object.String)
	f, err := os.Create(name.Value)
	if err != nil {
		return newError("unable to create file '%s'. Error: %s", name.Value, err)
	}
	defer f.Close()

	return NULL
}

func builtinRead(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}

	if args[0].Type() != object.STRING_OBJ {
		return newError("argument to 'read' must be STRING, got %s", args[0].Type())
	}

	name := args[0].(*object.String)
	data, err := os.ReadFile(name.Value)
	if err != nil {
		return newError("unable to read file '%s'. Error: %s", name.Value, err)
	}

	return &object.String{Value: string(data)}
}

func builtinWrite(args ...object.Object) object.Object {
	if len(args) != 2 {
		return newError("wrong number of arguments. got=%d, want=2", len(args))
	}

	if args[0].Type() != object.STRING_OBJ || args[1].Type() != object.STRING_OBJ {
		return newError("argument to 'write' must be STRING, got %s, %s", args[0].Type(), args[1].Type())
	}

	name := args[0].(*object.String)
	data := args[1].(*object.String)
	err := os.WriteFile(name.Value, []byte(data.Value), 0644)
	if err != nil {
		return newError("unable to write file '%s'. Error: %s", name.Value, err)
	}

	return NULL
}

func builtinDelete(args ...object.Object) object.Object {
	if len(args) != 1 {
		return newError("wrong number of arguments. got=%d, want=1", len(args))
	}

	if args[0].Type() != object.STRING_OBJ {
		return newError("argument to 'delete' must be STRING, got %s", args[0].Type())
	}

	name := args[0].(*object.String)
	err := os.Remove(name.Value)
	if err != nil {
		return newError("unable to remove file '%s'. Error: %s", name.Value, err)
	}

	return NULL
}

func builtinRename(args ...object.Object) object.Object {
	if len(args) != 2 {
		return newError("wrong number of arguments. got=%d, want=2", len(args))
	}

	if args[0].Type() != object.STRING_OBJ || args[1].Type() != object.STRING_OBJ {
		return newError("argument to 'rename' must be STRING, got %s, %s", args[0].Type(), args[1].Type())
	}

	old := args[0].(*object.String)
	new := args[1].(*object.String)
	err := os.Rename(old.Value, new.Value)
	if err != nil {
		return newError("unable to rename file '%s'. Error: %s", old.Value, err)
	}

	return NULL
}
