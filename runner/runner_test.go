package runner

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestCompleteScript(t *testing.T) {
	var out bytes.Buffer
	source := `
 const twice = fn(f) { fn(x) { f(f(x)) } };
 let inc = fn(x) { x + 1 };
 let n = 0;
 for (range i 3..0) { n += i; }
 println(twice(inc)(n));
 println(atoi(scanln()));
 println(args()[1]);
 exit("done");
 missing;`
	err := Run(source, strings.NewReader("42\n"), &out, []string{"test.lex", "argument"})
	if err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "8\n42\nargument\ndone" {
		t.Fatalf("output: %q", got)
	}
}

func TestScriptErrors(t *testing.T) {
	for _, source := range []string{`let = 2`, `1 / 0`, `break`, `continue`} {
		var out bytes.Buffer
		if err := Run(source, strings.NewReader(""), &out, nil); err == nil {
			t.Fatalf("expected error for %s", source)
		}
	}
	// Parse the entire file before executing any statements.
	var out bytes.Buffer
	if err := Run(`println("must not run"); let = 1`, strings.NewReader(""), &out, nil); err == nil || out.Len() != 0 {
		t.Fatal("executed malformed program")
	}
}

func TestGuessExample(t *testing.T) {
	source, err := os.ReadFile("../example/guess.lex")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Run(string(source), strings.NewReader("30\n70\n55\n"), &out, []string{"guess.lex"}); err != nil {
		t.Fatal(err)
	}
	if got := out.String(); got != "too low\ntoo high\nyou guessed it!\n" {
		t.Fatalf("got %q", got)
	}
}
