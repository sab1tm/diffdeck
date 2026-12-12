package ui

import (
	"context"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestChangeJumpsAndFreeScrolling(t *testing.T) {
	text := "@@ -1,32 +1,32 @@\n" + strings.Repeat(" context\n", 10) + "-old\n+new\n" + strings.Repeat(" context\n", 10) + "-old\n+new\n" + strings.Repeat(" context\n", 10)
	lines := formatPatch(context.Background(), text, syntax{})
	starts := changeStarts(lines)
	if !slices.Equal(starts, []int{10, 22}) {
		t.Fatal(starts)
	}
	m := &model{showDiff: true, height: 12, width: 60, request: 1}
	m.Update(result{id: 1, lines: lines, changes: starts})
	if m.scroll != 7 {
		t.Fatal(m.scroll)
	}
	for _, line := range strings.Split(ansi.Strip(m.View()), "\n") {
		if ansi.StringWidth(line) != m.width {
			t.Fatalf("line width %d: %q", ansi.StringWidth(line), line)
		}
	}
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	if m.scroll != 19 || m.active != 1 {
		t.Fatal(m.scroll, m.active)
	}
	m.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp})
	if m.scroll != 16 {
		t.Fatal(m.scroll)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.scroll != 7 || m.active != 0 {
		t.Fatal(m.scroll, m.active)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	if m.scroll != 0 {
		t.Fatal(m.scroll)
	}
}
