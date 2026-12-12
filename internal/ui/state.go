package ui

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type diffPosition struct {
	File                   string
	Scroll, Offset, Active int
}

type sessionState struct {
	Collapsed   map[string]bool
	Selected    string
	Cursor, Top int
	ShowHidden  bool
	Diff        diffPosition
}

func (m *model) statePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("%x.json", sha256.Sum256([]byte(m.root)))
	return filepath.Join(dir, "diffdeck", "sessions", name), nil
}

func (m *model) Restore() {
	file, err := m.statePath()
	if err != nil {
		return
	}
	m.restoreFile(file)
}

func (m *model) restoreFile(file string) {
	data, err := os.ReadFile(file)
	if err != nil {
		return
	}
	var state sessionState
	if json.Unmarshal(data, &state) != nil {
		return
	}
	if state.Collapsed != nil {
		m.collapsed = state.Collapsed
	}
	m.filter = !state.ShowHidden
	m.lastDiff = state.Diff
	m.restore = &state
}

func (m *model) restoreTree() {
	if m.restore == nil || len(m.rows) == 0 {
		return
	}
	state := m.restore
	m.restore = nil
	m.cursor = max(0, min(state.Cursor, len(m.rows)-1))
	for i, item := range m.rows {
		if item.key() == state.Selected {
			m.cursor = i
			break
		}
	}
	relative := max(0, state.Cursor-max(0, state.Top))
	m.top = max(0, m.cursor-relative)
}

func (m *model) rememberDiff(item row) {
	if item.file.Path != "" && m.patch.id != 0 {
		m.lastDiff = diffPosition{File: item.key(), Scroll: m.scroll, Offset: m.offset, Active: m.active}
	}
}

func (m *model) Save() error {
	if m.restore != nil || !m.ready {
		return nil
	}
	file, err := m.statePath()
	if err != nil {
		return err
	}
	return m.saveFile(file)
}

func (m *model) saveFile(file string) error {
	m.rememberDiff(m.openFile())
	data, err := json.Marshal(sessionState{
		Collapsed: m.collapsed, Selected: m.selected().key(),
		Cursor: m.cursor, Top: m.top, ShowHidden: !m.filter, Diff: m.lastDiff,
	})
	if err != nil {
		return err
	}
	dir := filepath.Dir(file)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".session-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(data)
	closeErr := tmp.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), file)
}
