package ui

import (
	"context"
	"slices"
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
	if got := ansi.Strip(lines[2].render(19, 9)); !strings.HasPrefix(got, "   2   t nextValue;") || ansi.StringWidth(got) != 19 {
		t.Fatalf("scrolled line: %q", got)
	}
	if got := ansi.Strip(lines[1].render(18, 0)); !strings.Contains(got, "2   old value") {
		t.Fatal(got)
	}
}

func TestWordChangesKeepCodeAndHighlightSeparateEdits(t *testing.T) {
	lines := []string{"@@ -1 +1 @@", "-call(old, stable, 10);", "+call(новый, stable, 20);"}
	edits := wordChanges(context.Background(), lines)
	if len(edits[1]) != 2 || len(edits[2]) != 2 || edits[1][0].text != "old" || edits[2][0].text != "новый" || edits[2][1].text != "20" {
		t.Fatal(edits)
	}
	renderer := codeRenderer{changes: edits[1], color: mint}
	renderer.write(editor, "call(o")
	renderer.write(editor, "ld, stable, 10);")
	if ansi.Strip(renderer.String()) != lines[1][1:] || len(renderer.changes) != 0 {
		t.Fatal(renderer.String())
	}
}

func TestWordChangesWithUnequalLineCounts(t *testing.T) {
	lines := []string{"@@ -1 +1,2 @@", "-return build(old);", "+return build(", "+  next);", " context", "+onlyAdded"}
	edits := wordChanges(context.Background(), lines)
	if len(edits) != 2 || len(edits[1]) != 1 || len(edits[3]) != 1 || edits[3][0].text != "next" {
		t.Fatal(edits)
	}
}

func TestBinaryPatchSummary(t *testing.T) {
	for text, want := range map[string]string{
		"diff --git a/x.bin b/x.bin\nnew file mode 100755\nindex 0000000..1234567\nBinary files /dev/null and b/x.bin differ\n":     "Binary file added",
		"diff --git a/x.bin b/x.bin\ndeleted file mode 100644\nindex 1234567..0000000\nBinary files a/x.bin and /dev/null differ\n": "Binary file deleted",
		"diff --git a/x.bin b/x.bin\nindex 1234567..89abcde 100644\nBinary files a/x.bin and b/x.bin differ\n":                      "Binary file changed",
	} {
		lines := formatPatch(context.Background(), text, syntax{})
		if len(lines) != 1 || ansi.Strip(lines[0].body) != want || !slices.Equal(notes(lines), []string{want}) {
			t.Fatalf("%q: %+v", want, lines)
		}
	}
}

func TestModeChangeSummary(t *testing.T) {
	text := "diff --git a/A.java b/A.java\nold mode 100644\nnew mode 100755\n"
	lines := formatPatch(context.Background(), text, syntax{})
	if len(lines) != 1 || ansi.Strip(lines[0].body) != "File mode 100644 → 100755 (executable)" {
		t.Fatalf("%+v", lines)
	}
}
