package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/x/ansi"
)

func TestMultilineJavaAndHorizontalScroll(t *testing.T) {
	ctx := context.Background()
	lexer := lexers.Match("Service.java")
	source := syntax{
		before: tokenize(ctx, lexer, []byte("/*\nold value\n*/\n")),
		after:  tokenize(ctx, lexer, []byte("class Service {\npublic int nextValue;\n}\n")),
	}
	if !source.before[1][0].Type.InCategory(chroma.Comment) {
		t.Fatal("missing multiline comment")
	}
	lines := formatPatch(ctx, "@@ -2 +2 @@\n-old value\n+public int nextValue;\n", source)
	if len(lines) != 3 {
		t.Fatal(lines)
	}
	if got := ansi.Strip(lines[2].render(19, 9)); !strings.HasPrefix(got, "   2 + t nextValue;") || ansi.StringWidth(got) != 19 {
		t.Fatalf("scrolled line: %q", got)
	}
	if got := ansi.Strip(lines[1].render(18, 0)); !strings.Contains(got, "2 - old value") {
		t.Fatal(got)
	}
}
