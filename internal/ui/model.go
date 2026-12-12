package ui

import (
	"context"
	"diffdeck/internal/worktree"
	tea "github.com/charmbracelet/bubbletea"
)

type row struct {
	repo *worktree.Snapshot
	file worktree.Change
}

type result struct {
	id        uint64
	lines     []string
	truncated bool
}

type model struct {
	ctx                 context.Context
	root                string
	git                 *worktree.Git
	updates             <-chan worktree.Update
	data                worktree.Update
	collapsed           map[string]bool
	rows                []row
	cursor, top, scroll int
	width, height       int
	focusDiff, full     bool
	request             uint64
	cancel              context.CancelFunc
	patch               result
}

func New(ctx context.Context, root string, git *worktree.Git, updates <-chan worktree.Update) tea.Model {
	return &model{ctx: ctx, root: root, git: git, updates: updates, collapsed: make(map[string]bool), data: worktree.Update{Status: "Scanning…"}}
}

func (m *model) Init() tea.Cmd {
	return func() tea.Msg {
		select {
		case u := <-m.updates:
			return u
		case <-m.ctx.Done():
			return nil
		}
	}
}

func (m *model) selected() row {
	if len(m.rows) == 0 {
		return row{}
	}
	return m.rows[m.cursor]
}

func (m *model) rebuild(previous row) {
	m.rows = nil
	selected := -1
	for _, repo := range m.data.Repos {
		if len(repo.Changes) == 0 && repo.Err == nil {
			continue
		}
		same := previous.repo != nil && previous.repo.Root == repo.Root
		if same && (previous.file.Path == "" || m.collapsed[repo.Root]) {
			selected = len(m.rows)
		}
		m.rows = append(m.rows, row{repo: repo})
		if m.collapsed[repo.Root] {
			continue
		}
		for _, file := range repo.Changes {
			if same && previous.file.Path == file.Path {
				selected = len(m.rows)
			}
			m.rows = append(m.rows, row{repo, file})
		}
	}
	if selected < 0 {
		selected = min(m.cursor, len(m.rows)-1)
		if selected >= 0 && m.rows[selected].file.Path == "" && selected+1 < len(m.rows) && m.rows[selected+1].file.Path != "" {
			selected++
		}
	}
	m.cursor = max(0, selected)
	if len(m.rows) == 0 {
		m.focusDiff = false
		m.full = false
	}
}

func (m *model) load(previous row) tea.Cmd {
	current := m.selected()
	if previous == current {
		return nil
	}
	m.request++
	if m.cancel != nil {
		m.cancel()
	}
	if current.repo == nil || previous.repo == nil || current.repo.Root != previous.repo.Root || current.file.Path != previous.file.Path {
		m.scroll = 0
		m.patch = result{}
	}
	if current.file.Path == "" {
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	id := m.request
	return func() tea.Msg {
		patch, err := m.git.Diff(ctx, *current.repo, current.file)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return result{id: id, lines: []string{clean(err.Error())}}
		}
		return result{id, formatPatch(patch.Text), patch.Truncated}
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	previous := m.selected()
	var next tea.Cmd
	switch event := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = event.Width, event.Height
	case worktree.Update:
		m.data = event
		m.rebuild(previous)
		next = m.Init()
	case result:
		if event.id == m.request {
			m.patch = event
		}
	case tea.KeyMsg:
		key := event.String()
		switch key {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "tab":
			if !m.full {
				m.focusDiff = !m.focusDiff
			}
		case "enter":
			if previous.file.Path != "" {
				m.full = true
				m.focusDiff = true
			}
		case "esc":
			m.full = false
			m.focusDiff = false
		case "up", "down":
			delta := 1
			if key == "up" {
				delta = -1
			}
			if m.focusDiff {
				m.scroll += delta
			} else {
				m.cursor = max(0, min(len(m.rows)-1, m.cursor+delta))
			}
		case "left", "right":
			if !m.focusDiff && previous.repo != nil {
				m.collapsed[previous.repo.Root] = key == "left"
				m.rebuild(previous)
			}
		}
	}
	load := m.load(previous)
	visible := max(1, m.height-2)
	m.scroll = max(0, min(m.scroll, len(m.patch.lines)-visible))
	m.top = max(0, min(m.top, m.cursor, len(m.rows)-visible))
	m.top = max(m.top, m.cursor-visible+1)
	return m, tea.Batch(next, load)
}
