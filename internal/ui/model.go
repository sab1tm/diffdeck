package ui

import (
	"context"

	"diffdeck/internal/worktree"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type result struct {
	id        uint64
	lines     []patchLine
	widest    int
	truncated bool
}

type model struct {
	ctx                 context.Context
	root                string
	git                 *worktree.Git
	updates             <-chan worktree.Update
	data                worktree.Update
	collapsed           map[string]bool
	exclude             map[string]bool
	filter              bool
	hiddenCount         int
	rows                []row
	cursor, top, scroll int
	offset              int
	width, height       int
	showDiff            bool
	request             uint64
	cancel              context.CancelFunc
	patch               result
}

func New(ctx context.Context, root string, git *worktree.Git, updates <-chan worktree.Update) tea.Model {
	return &model{
		ctx: ctx, root: root, git: git, updates: updates,
		collapsed: make(map[string]bool),
		filter:    true, exclude: filters(),
		data: worktree.Update{Status: "Scanning…"},
	}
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

func (m *model) openFile() row {
	if m.showDiff {
		return m.selected()
	}
	return row{}
}

func (m *model) load(previous row) tea.Cmd {
	current := m.openFile()
	if previous.repo == current.repo && previous.file == current.file {
		return nil
	}
	m.request++
	if m.cancel != nil {
		m.cancel()
	}
	if current.repo == nil || previous.repo == nil || current.repo.Root != previous.repo.Root || current.file.Path != previous.file.Path {
		m.scroll = 0
		m.offset = 0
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
			return result{id: id, lines: []patchLine{{body: clean(err.Error())}}}
		}
		lines := formatPatch(ctx, patch.Text, m.syntax(ctx, current, patch))
		widest := 0
		for _, line := range lines {
			widest = max(widest, line.width+ansi.StringWidth(line.gutter))
		}
		return result{id: id, lines: lines, widest: widest, truncated: patch.Truncated}
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	previous := m.selected()
	opened := m.openFile()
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
		case "f":
			if !m.showDiff {
				m.filter = !m.filter
				m.rebuild(previous)
			}
		case "enter":
			if previous.file.Path != "" {
				m.showDiff = true
			} else if previous.repo != nil {
				m.toggle(!m.collapsed[previous.key()])
			}
		case "esc":
			m.showDiff = false
		case "up", "down":
			delta := 1
			if key == "up" {
				delta = -1
			}
			if m.showDiff {
				m.scroll += delta
			} else {
				m.cursor = max(0, min(len(m.rows)-1, m.cursor+delta))
			}
		case "left", "right":
			if m.showDiff {
				if key == "right" {
					m.offset += 8
				} else {
					m.offset -= 8
				}
			} else if previous.repo != nil {
				m.toggle(key == "left")
			}
		}
	}
	load := m.load(opened)
	m.offset = max(0, min(m.offset, m.patch.widest-m.width))
	visible := max(1, m.height-2)
	m.scroll = max(0, min(m.scroll, len(m.patch.lines)-visible))
	m.top = max(0, min(m.top, m.cursor, len(m.rows)-visible))
	m.top = max(m.top, m.cursor-visible+1)
	return m, tea.Batch(next, load)
}
