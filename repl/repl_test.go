package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestPersistentEnvironmentAndErrors(t *testing.T) {
	var out bytes.Buffer
	Start(strings.NewReader("let x = 4\nx + 1\nlet = 1\nx\nmissing\nx\n"), &out)
	got := out.String()
	if !strings.HasPrefix(got, ">> >> 5\n>>  parser errors:\n") || !strings.Contains(got, ">> 4\n>> ERROR: identifier not found: missing\n>> 4\n>> ") {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestScanlnSharesInputWithREPL(t *testing.T) {
	var out bytes.Buffer
	Start(strings.NewReader("let name = scanln()\nAda Lovelace\nprintln(name)\n1 + 2\nexit(\"bye\")\nmissing\n"), &out)
	want := ">> >> Ada Lovelace\nnull\n>> 3\n>> bye"
	if got := out.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFinalLineWithoutNewline(t *testing.T) {
	var out bytes.Buffer
	Start(strings.NewReader("2 * 3"), &out)
	if got := out.String(); got != ">> 6\n" {
		t.Fatalf("got %q", got)
	}
}
