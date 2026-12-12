package ui

import (
	"context"
	"path/filepath"
	"testing"

	"diffdeck/internal/worktree"
	tea "github.com/charmbracelet/bubbletea"
)

func TestRestoreViewAfterRestart(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sessions", "state.json")
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "project"}, Changes: []worktree.Change{
		{Path: "src/a"}, {Path: "test/b"}, {Path: "test/c"}, {Path: "test/d"},
	}}
	start := func() *model {
		m := New(context.Background(), ".", nil, nil)
		m.restoreFile(file)
		m.Update(tea.WindowSizeMsg{Width: 40, Height: 6})
		m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo}})
		return m
	}
	open := func(m *model) {
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m.Update(result{id: m.request, lines: make([]patchLine, 100), changes: []int{10, 40}, widest: 80})
	}
	m := start()
	m.Update(tea.KeyMsg{Type: tea.KeyLeft})
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	open(m)
	m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if err := m.saveFile(file); err != nil {
		t.Fatal(err)
	}
	restored := start()
	if restored.showDiff || restored.selected().file.Path != "test/c" || restored.top != m.top || !restored.collapsed[restored.rows[1].key()] {
		t.Fatal(restored.View())
	}
	open(restored)
	if restored.offset != 8 || restored.scroll != m.scroll || restored.active != 1 {
		t.Fatal(restored.offset, restored.scroll, restored.active)
	}
}
