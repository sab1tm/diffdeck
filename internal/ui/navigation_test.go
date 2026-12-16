package ui

import (
	"context"
	"slices"
	"strings"
	"testing"

	"diffdeck/internal/worktree"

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

func TestEveryScreenFillsTheTerminal(t *testing.T) {
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "/work/service-with-a-long-name"}, Branch: "feature/very-long-branch-name", Changes: []worktree.Change{
		{Path: "src/main/java/kz/app/Controller.java", Kind: 'M', Counts: worktree.Counts{Added: 12, Deleted: 3}},
		{Path: "README.md", Kind: 'D', Counts: worktree.Counts{Deleted: 40}},
	}}
	other := &worktree.Snapshot{Repository: worktree.Repository{Root: "/work/web"}, Branch: "main", Changes: []worktree.Change{{Path: "app.css", Kind: 'A'}}}
	lines := formatPatch(context.Background(), "@@ -1 +1 @@\n-old\n+new\n", syntax{})
	screens := map[string]func(m *model){
		"empty": func(m *model) { m.Update(worktree.Update{}) },
		"tree":  func(m *model) { m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo, other}}) },
		"diff": func(m *model) {
			m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo, other}})
			m.showDiff, m.request = true, 1
			m.Update(result{id: 1, lines: lines, changes: changeStarts(lines)})
		},
		"help": func(m *model) { m.help = true },
		"binary": func(m *model) {
			m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo, other}})
			binary := formatPatch(context.Background(), "diff --git a/x.png b/x.png\nindex 1..2 100644\nBinary files a/x.png and b/x.png differ\n", syntax{})
			m.showDiff, m.request = true, 1
			m.Update(result{id: 1, lines: binary})
		},
	}
	for name, setup := range screens {
		for _, width := range []int{1, 8, 23, 24, 36, 47, 80} {
			for _, height := range []int{1, 2, 3, 4, 7, 8, 22, 40} {
				m := New(context.Background(), "/work", nil, nil)
				m.Update(tea.WindowSizeMsg{Width: width, Height: height})
				setup(m)
				got := strings.Split(m.View(), "\n")
				if len(got) != height {
					t.Fatalf("%s %dx%d: %d lines", name, width, height, len(got))
				}
				for _, line := range got {
					if ansi.StringWidth(line) != width {
						t.Fatalf("%s %dx%d: width %d: %q", name, width, height, ansi.StringWidth(line), ansi.Strip(line))
					}
				}
			}
		}
	}
}

func TestClickSelectsTheRowUnderThePointer(t *testing.T) {
	m := New(context.Background(), "/work", nil, nil)
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 12})
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "/work/app"}, Branch: "main", Changes: []worktree.Change{{Path: "a.go"}, {Path: "b.go"}}}
	m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo}})
	for y, line := range strings.Split(ansi.Strip(m.View()), "\n") {
		if !strings.HasSuffix(strings.TrimSpace(line), "b.go") {
			continue
		}
		m.Update(tea.MouseMsg{X: 5, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
		if m.selected().file.Path != "b.go" {
			t.Fatal(m.selected().file.Path)
		}
		return
	}
	t.Fatal(m.View())
}
