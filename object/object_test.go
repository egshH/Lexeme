package object

import "testing"

func TestHashKeys(t *testing.T) {
	a := &String{Value: "hello"}
	b := &String{Value: "hello"}
	c := &String{Value: "world"}
	if a.HashKey() != b.HashKey() || a.HashKey() == c.HashKey() {
		t.Fatal("string hash does not depend on value")
	}
	if (&Integer{Value: 1}).HashKey() == (&Boolean{Value: true}).HashKey() {
		t.Fatal("hash keys lost type information")
	}
	if (&Boolean{Value: false}).HashKey() == (&Boolean{Value: true}).HashKey() {
		t.Fatal("boolean hash collision")
	}
}

func TestLexicalAssignmentAndConstants(t *testing.T) {
	outer := NewEnvironment()
	outer.Define("x", &Integer{Value: 1}, true)
	inner := NewEnclosedEnvironment(outer)
	if got := inner.Assign("x", &Integer{Value: 2}); got.Type() != ERROR_OBJ {
		t.Fatal("modified outer constant")
	}
	inner.Define("x", &Integer{Value: 3}, false)
	inner.Assign("x", &Integer{Value: 4})
	value, _ := outer.Get("x")
	if value.(*Integer).Value != 1 {
		t.Fatal("shadowing changed outer scope")
	}
	outer.Set("n", &Integer{Value: 0})
	inner.Assign("n", &Integer{Value: 5})
	value, _ = outer.Get("n")
	if value.(*Integer).Value != 5 {
		t.Fatal("assignment did not find outer binding")
	}
}
