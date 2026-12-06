package object

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

// Environment stores bindings for one evaluation session.
type Environment struct {
	store     map[string]Object
	outer     *Environment
	output    io.Writer
	input     *bufio.Reader
	arguments []string
	consts    map[string]bool
}

func NewEnvironment() *Environment {
	return &Environment{store: make(map[string]Object)}
}

func (e *Environment) Get(name string) (Object, bool) {
	value, ok := e.store[name]
	if !ok && e.outer != nil {
		return e.outer.Get(name)
	}
	return value, ok
}

func (e *Environment) Set(name string, value Object) Object {
	if e.store == nil {
		e.store = make(map[string]Object)
	}
	e.store[name] = value
	return value
}

// NewEnclosedEnvironment creates a lexical scope whose free names resolve in outer.
func NewEnclosedEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	return env
}

// SetOutput selects where print and println write in this session.
func (e *Environment) SetOutput(out io.Writer) { e.output = out }
func (e *Environment) Output() io.Writer {
	if e.output != nil {
		return e.output
	}
	if e.outer != nil {
		return e.outer.Output()
	}
	return os.Stdout
}

func (e *Environment) Define(name string, value Object, constant bool) Object {
	if e.consts[name] {
		return &Error{Message: "unable to reassign constant: " + name}
	}
	e.Set(name, value)
	if constant {
		if e.consts == nil {
			e.consts = make(map[string]bool)
		}
		e.consts[name] = true
	}
	return value
}
func (e *Environment) Assign(name string, value Object) Object {
	if _, ok := e.store[name]; !ok {
		if e.outer != nil {
			return e.outer.Assign(name, value)
		}
		return &Error{Message: fmt.Sprintf("identifier not found: %s", name)}
	}
	if e.consts[name] {
		return &Error{Message: "unable to reassign constant: " + name}
	}
	return e.Set(name, value)
}
func (e *Environment) IsConst(name string) bool {
	if _, ok := e.store[name]; ok {
		return e.consts[name]
	}
	return e.outer != nil && e.outer.IsConst(name)
}
func (e *Environment) SetInput(in io.Reader) {
	if reader, ok := in.(*bufio.Reader); ok {
		e.input = reader
	} else {
		e.input = bufio.NewReader(in)
	}
}
func (e *Environment) Input() *bufio.Reader {
	if e.input != nil {
		return e.input
	}
	if e.outer != nil {
		return e.outer.Input()
	}
	e.input = bufio.NewReader(os.Stdin)
	return e.input
}
func (e *Environment) SetArgs(args []string) { e.arguments = append([]string{}, args...) }
func (e *Environment) Args() []string {
	if e.arguments != nil {
		return append([]string{}, e.arguments...)
	}
	if e.outer != nil {
		return e.outer.Args()
	}
	return append([]string{}, os.Args[1:]...)
}
