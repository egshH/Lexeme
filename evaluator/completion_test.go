package evaluator

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egshH/Lexeme/object"
)

func TestCompletedInterpreter(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{`fn(x) { x + 2 }(5)`, `7`},
		{`let identity = fn(x) { return x; 99 }; identity(5)`, `5`},
		{`let add = fn(x, y) { x + y }; add(add(1, 2), 3)`, `6`},
		{`let factorial = fn(n) { if (n == 0) { 1 } else { n * factorial(n - 1) } }; factorial(10)`, `3628800`},
		{`let newAdder = fn(x) { fn(y) { x + y } }; newAdder(2)(3)`, `5`},
		{`let x = 10; let f = fn(x) { let x = 3; x }; f(1) + x`, `13`},
		{`let f = fn() { let x = 10; }; f()`, `null`},
		{`fn() {}()`, `null`},
		{`let f = fn() { return; }; f()`, `null`},
		{`let make = fn() { let n = 0; fn() { n += 1; n } }; let next = make(); next(); next()`, `2`},
		{`"Hello" + " " + "World"`, `Hello World`},
		{`"a" == "a"`, `true`}, {`"a" != "b"`, `true`},
		{`"hello"[1]`, `e`}, {`"hello"[-1]`, `null`}, {`"hello"[5]`, `null`},
		{`[1, 2 * 2, 3 + 3]`, `[1, 4, 6]`},
		{`[1, 2, 3][1 + 1]`, `3`}, {`[][0]`, `null`}, {`[1][-1]`, `null`}, {`[1][1]`, `null`},
		{`{"one": 1, "two": 2}["one"]`, `1`},
		{`let two = "two"; {two: 1 + 1}["two"]`, `2`},
		{`{1: 10, true: 20, false: 30}[true]`, `20`},
		{`{1: 10, true: 20}[1]`, `10`}, {`{}["missing"]`, `null`},
		{`len("")`, `0`}, {`len("four")`, `4`}, {`len([1, 2])`, `2`},
		{`first([1, 2])`, `1`}, {`last([1, 2])`, `2`}, {`first([])`, `null`}, {`last([])`, `null`},
		{`tail([1, 2, 3])`, `[2, 3]`}, {`tail([1])`, `[]`}, {`tail([])`, `null`},
		{`pop([1, 2, 3])`, `[1, 2]`}, {`pop([1])`, `[]`}, {`pop([])`, `null`},
		{`let a = [1]; let b = push(a, 2); [a, b]`, `[[1], [1, 2]]`},
		{`let a = [1, 2]; let b = tail(a); b[0] = 9; a`, `[1, 2]`},
		{`let a = [1, 2]; let b = pop(a); b[0] = 9; a`, `[1, 2]`},
		{`let len = fn(x) { 99 }; len("x")`, `99`},
		{`let a = 1; a = 2; a += 3; a -= 1; a`, `4`},
		{`let a = 1; let b = a; a++; [a, b]`, `[2, 1]`},
		{`let a = [1]; a[0] += 2; a[0]--; a`, `[2]`},
		{`let a = {"x": 1}; a["x"] = 2; a["y"] = 3; [a["x"], a["y"]]`, `[2, 3]`},
		{`let a = [[1]]; a[0][0]++; a`, `[[2]]`},
		{`let a = [1]; let n = 0; let idx = fn() { n++; 0 }; a[idx()] += 5; [a, n]`, `[[6], 1]`},
		{`let n = 0; for (n < 5) { n++ }; n`, `5`},
		{`let n = 0; for { n++; if (n == 3) { break; } }; n`, `3`},
		{`let n = 0; let sum = 0; for (n < 5) { n++; if (n == 3) { continue; } sum += n; }; sum`, `12`},
		{`let n = 0; for (range i 0..5) { n += i }; n`, `10`},
		{`let n = 0; for (range i 5..0) { n += i }; n`, `15`},
		{`let n = 0; for (range i 2..2) { n++ }; n`, `0`},
		{`let n = 0; for (range i 0..5) { if (i == 1) { continue; } if (i == 4) { break; } n += i }; n`, `5`},
		{`let n = 0; for (range i 0..3) { for { n++; break; } }; n`, `3`},
		{`let f = fn() { for { return 7; } }; f()`, `7`},
		{`let f = fn() { for (range i 5..0) { return i; } }; f()`, `5`},
		{`let i = 9; for (range i 0..2) { const x = i; }; i`, `9`},
		{`const x = 1; fn(x) { x = 2; x }(0) + x`, `3`},
		{`try { missing; } catch(e) { e }`, `ERROR: identifier not found: missing`},
		{`try { missing; }; 5`, `5`},
		{`let n = 0; try { n = 1; } catch(e) { n = 9; }; n`, `1`},
		{`fn() { try { return 8; } }()`, `8`},
		{`fn() { try { missing; } catch(e) { return 9; } }()`, `9`},
		{`let n = 0; for { try { n++; break; } }; n`, `1`},
		{`atoi("-123")`, `-123`}, {`itoa(65)`, `A`}, {`itoa(1040)`, `А`},
		{`rand(5, 6)`, `5`},
		{`let a = []; a == a`, `true`},
		{`[] == []`, `false`},
	} {
		t.Run(tt.input, func(t *testing.T) {
			got := evaluate(t, tt.input, object.NewEnvironment())
			if got == nil || got.Inspect() != tt.want {
				t.Fatalf("got %T (%v), want %q", got, got, tt.want)
			}
		})
	}
}

func TestBookMapAndReduce(t *testing.T) {
	input := `
 let map = fn(arr, f) {
  let iter = fn(arr, accumulated) {
   if (len(arr) == 0) { accumulated }
   else { iter(tail(arr), push(accumulated, f(first(arr)))) }
  }; iter(arr, [])
 };
 let reduce = fn(arr, initial, f) {
  let iter = fn(arr, result) {
   if (len(arr) == 0) { result }
   else { iter(tail(arr), f(result, first(arr))) }
  }; iter(arr, initial)
 };
 let doubled = map([1, 2, 3, 4], fn(x) { x * 2 });
 [doubled, reduce(doubled, 0, fn(a, b) { a + b })]`
	if got := evaluate(t, input, object.NewEnvironment()).Inspect(); got != `[[2, 4, 6, 8], 20]` {
		t.Fatal(got)
	}
}

func TestCompletedErrors(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{`fn(x) { x }()`, `wrong number of arguments. got=0, want=1`},
		{`fn() {}(1)`, `wrong number of arguments. got=1, want=0`},
		{`1(2)`, `not a function: INTEGER`},
		{`fn() { missing }()`, `identifier not found: missing`},
		{`[1, missing, 3]`, `identifier not found: missing`},
		{`fn(x) { 1 }(missing)`, `identifier not found: missing`},
		{`{"x": missing}`, `identifier not found: missing`},
		{`{missing: 1}`, `identifier not found: missing`},
		{`{fn(x) { x }: 1}`, `unusable as hash key: FUNCTION`},
		{`{}[[]]`, `unusable as hash key: ARRAY`},
		{`1[0]`, `index operator not supported: INTEGER`},
		{`[1][true]`, `index operator not supported: ARRAY`},
		{`"a" - "b"`, `unknown operator: STRING - STRING`},
		{`len(1)`, "argument to `len` not supported, got INTEGER"},
		{`len()`, `wrong number of arguments. got=0, want=1`},
		{`len("a", "b")`, `wrong number of arguments. got=2, want=1`},
		{`first(1)`, "argument to `first` must be ARRAY, got INTEGER"},
		{`last()`, `wrong number of arguments. got=0, want=1`},
		{`tail(1)`, "argument to `tail` must be ARRAY, got INTEGER"},
		{`pop(1)`, "argument to `pop` must be ARRAY, got INTEGER"},
		{`push([])`, `wrong number of arguments. got=1, want=2`},
		{`push(1, 2)`, "argument to `push` must be ARRAY, got INTEGER"},
		{`const x = 1; x = 2`, `unable to reassign constant: x`},
		{`const x = 1; fn() { x++ }()`, `unable to reassign constant: x`},
		{`const x = 1; let x = 2`, `unable to reassign constant: x`},
		{`const a = [1]; a[0] = 2`, `unable to reassign constant: a`},
		{`let a = [1]; a[1] = 2`, `index 1 out of bounds`},
		{`let a = [1]; a[-1]++`, `index -1 out of bounds`},
		{`let a = [1]; a[true] = 2`, `array index must be INTEGER, got BOOLEAN`},
		{`let a = {}; a[fn() {}] = 2`, `unusable as hash key: FUNCTION`},
		{`let x = 1; x += "a"`, `operator += requires INTEGER operands, got INTEGER and STRING`},
		{`x = 1`, `identifier not found: x`},
		{`break`, `unexpected break keyword`}, {`continue`, `unexpected continue keyword`},
		{`for { fn() { break; }(); }`, `unexpected break keyword`},
		{`fn() { continue; }()`, `unexpected continue keyword`},
		{`for (range i "a"..3) {}`, `range bounds must be INTEGERS, got STRING`},
		{`for (missing) {}`, `identifier not found: missing`},
		{`for { missing; }`, `identifier not found: missing`},
		{`for (range i 0..2) { missing; }`, `identifier not found: missing`},
		{`try { missing; } catch(e) { e = "x" }`, `unable to reassign constant: e`},
		{`rand(3, 3)`, `rand requires min < max`},
		{`rand(5, 1)`, `rand requires min < max`},
	} {
		t.Run(tt.input, func(t *testing.T) {
			got := evaluate(t, tt.input, object.NewEnvironment())
			err, ok := got.(*object.Error)
			if !ok || err.Message != tt.want {
				t.Fatalf("got %T (%+v), want error %q", got, got, tt.want)
			}
		})
	}
}

func TestSessionBuiltins(t *testing.T) {
	env := object.NewEnvironment()
	var out bytes.Buffer
	env.SetOutput(&out)
	env.SetInput(strings.NewReader("hello world\r\nlast"))
	env.SetArgs([]string{"test.lex", "one"})
	result := evaluate(t, `print("a", 1); println("b", 2); [scanln(), scanln(), args()]`, env)
	if out.String() != "a1b2\n" {
		t.Fatalf("output: %q", out.String())
	}
	if result.Inspect() != `[hello world, last, [test.lex, one]]` {
		t.Fatal(result.Inspect())
	}
	if got := evaluate(t, `scanln()`, env); got.Type() != object.ERROR_OBJ {
		t.Fatal("expected EOF error")
	}
	if got := evaluate(t, `fn() { exit("bye") }(); missing`, env); got.Type() != object.EXIT_OBJ {
		t.Fatalf("exit returned %v", got)
	}
	if out.String() != "a1b2\nbye" {
		t.Fatal(out.String())
	}
	for _, input := range []string{`scanln(1)`, `args(1)`} {
		if got := evaluate(t, input, env); got.Type() != object.ERROR_OBJ {
			t.Fatal(input)
		}
	}
}

func TestFileBuiltins(t *testing.T) {
	env := object.NewEnvironment()
	file := filepath.Join(t.TempDir(), "data.txt")
	renamed := file + ".renamed"
	input := fmt.Sprintf(`let path = %q; create(path); write(path, "hello"); let data = read(path); rename(path, %q); [data, exists(path), exists(%q)]`, file, renamed, renamed)
	if got := evaluate(t, input, env).Inspect(); got != `[hello, false, true]` {
		t.Fatal(got)
	}
	if got := evaluate(t, fmt.Sprintf(`delete(%q); exists(%q)`, renamed, renamed), env); got != FALSE {
		t.Fatal(got)
	}
	if got := evaluate(t, fmt.Sprintf(`read(%q)`, renamed), env); got.Type() != object.ERROR_OBJ {
		t.Fatal("expected missing file error")
	}
}

func TestBuiltinInvalidArguments(t *testing.T) {
	for _, name := range []string{"len", "first", "last", "tail", "pop", "push", "atoi", "itoa", "rand", "exists", "create", "read", "write", "delete", "rename"} {
		t.Run(name, func(t *testing.T) {
			for _, input := range []string{name + "()", name + "(true, true, true)", name + "(true)", name + "(true, true)"} {
				if got := evaluate(t, input, object.NewEnvironment()); got.Type() != object.ERROR_OBJ {
					t.Fatalf("%s: expected error, got %v", input, got)
				}
			}
		})
	}
	if got := evaluate(t, `atoi("not a number")`, object.NewEnvironment()); got.Type() != object.ERROR_OBJ {
		t.Fatal("expected conversion error")
	}
}
