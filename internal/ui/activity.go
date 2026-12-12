package ui

import (
	"path/filepath"
	"time"

	"diffdeck/internal/worktree"
	tea "github.com/charmbracelet/bubbletea"
)

type flashExpired time.Time

func (m *model) flash(update worktree.Update) tea.Cmd {
	if len(update.Touched) == 0 {
		return nil
	}
	const duration = 1500 * time.Millisecond
	until := time.Now().Add(duration)
	for path := range update.Touched {
		m.recent[path] = until
	}
	return tea.Tick(duration, func(now time.Time) tea.Msg { return flashExpired(now) })
}

func (m *model) treeIndex(y int) int {
	index := m.top + y
	if y == 0 && m.height > 3 && index < len(m.rows) {
		for m.rows[index].parent >= 0 {
			index = m.rows[index].parent
		}
	}
	return index
}

func (m *model) isRecent(item row) bool {
	if len(m.recent) == 0 {
		return false
	}
	_, ok := m.recent[filepath.Join(item.repo.Root, filepath.FromSlash(item.file.Path))]
	return ok
}
