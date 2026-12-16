package ui

import (
	"context"
	"time"

	"diffdeck/internal/worktree"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

type result struct {
	id        uint64
	lines     []patchLine
	widest    int
	changes   []int
	truncated bool
}

type model struct {
	ready               bool
	restore             *sessionState
	lastDiff            diffPosition
	clickedFile         string
	clickedAt           time.Time
	icons               treeIcons
	ctx                 context.Context
	root                string
	git                 *worktree.Git
	updates             <-chan worktree.Update
	data                worktree.Update
	collapsed           map[string]bool
	exclude             map[string]bool
	filter              bool
	hiddenCount         int
	files               int
	totals              worktree.Counts
	recent              map[string]time.Time
	rows                []row
	cursor, top, scroll int
	offset              int
	active              int
	width, height       int
	showDiff            bool
	help, blurred       bool
	helpTop             int
	request             uint64
	cancel              context.CancelFunc
	patch               result
}

func New(ctx context.Context, root string, git *worktree.Git, updates <-chan worktree.Update) *model {
	return &model{
		icons: terminalIcons(),
		ctx:   ctx, root: root, git: git, updates: updates,
		collapsed: make(map[string]bool),
		recent:    make(map[string]time.Time),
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
		m.rememberDiff(previous)
		m.scroll = 0
		m.offset = 0
		m.patch = result{}
		m.active = -1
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
		return result{id: id, lines: lines, widest: widest, changes: changeStarts(lines), truncated: patch.Truncated}
	}
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	previous := m.selected()
	opened := m.openFile()
	var next tea.Cmd
	switch event := msg.(type) {
	case tea.FocusMsg:
		m.blurred = false
	case tea.BlurMsg:
		m.blurred = true
		m.clickedFile = ""
	case tea.WindowSizeMsg:
		m.width, m.height = event.Width, event.Height
		m.scrollHelp(0)
	case flashExpired:
		for key, until := range m.recent {
			if !until.After(time.Time(event)) {
				delete(m.recent, key)
			}
		}
	case worktree.Update:
		m.ready = true
		next = tea.Batch(m.Init(), m.flash(event))
		m.data = event
		m.rebuild(previous)
		m.restoreTree()
	case result:
		if event.id == m.request {
			first := m.patch.id == 0
			m.patch = event
			if first && m.lastDiff.File != "" && m.lastDiff.File == m.selected().key() {
				m.scroll = m.lastDiff.Scroll
				m.offset = m.lastDiff.Offset
				m.active = max(-1, min(m.lastDiff.Active, len(event.changes)-1))
			} else if first {
				m.jump(0)
			} else {
				m.active = min(m.active, len(event.changes)-1)
			}
		}
	case tea.MouseMsg:
		if event.Action == tea.MouseActionPress {
			m.mousePress(event)
		}
	case tea.KeyMsg:
		m.clickedFile = ""
		key := event.String()
		if m.help && key != "q" && key != "ctrl+c" {
			switch key {
			case "?", "esc":
				m.help = false
			case "up", "pgup":
				m.scrollHelp(-1)
			case "down", "pgdown":
				m.scrollHelp(1)
			}
			return m, nil
		}
		switch key {
		case "?":
			m.help, m.helpTop = true, 0
		case "ctrl+c", "q":
			return m, tea.Quit
		case "f":
			if !m.showDiff {
				m.restore = nil
				m.filter = !m.filter
				m.rebuild(previous)
			}
		case "enter":
			m.activate()
		case "esc":
			m.showDiff = false
		case "pgup":
			m.move(-max(1, m.contentHeight()-3))
		case "pgdown":
			m.move(max(1, m.contentHeight()-3))
		case "up", "down":
			delta := 1
			if key == "up" {
				delta = -1
			}
			if m.showDiff {
				m.nextChange(delta)
			} else {
				m.move(delta)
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
	m.offset = max(0, min(m.offset, m.patch.widest+1-m.width))
	visible := max(1, m.height-2)
	m.scroll = max(0, min(m.scroll, len(m.patch.lines)-visible))
	visible = max(1, m.contentHeight()-2)
	if m.height < 3 {
		return m, tea.Batch(next, load)
	}
	m.top = max(0, min(m.top, m.cursor, len(m.rows)-visible))
	m.top = max(m.top, m.cursor-visible+1)
	if visible > 1 && m.top > 0 && m.top == m.cursor && m.rows[m.top].parent >= 0 {
		m.top--
	}
	return m, tea.Batch(next, load)
}

func (m *model) mousePress(event tea.MouseMsg) {
	previous := m.clickedFile
	m.clickedFile = ""
	if m.help {
		switch event.Button {
		case tea.MouseButtonWheelUp:
			m.scrollHelp(-1)
		case tea.MouseButtonWheelDown:
			m.scrollHelp(1)
		case tea.MouseButtonLeft:
			m.help = false
		}
		return
	}
	if event.Button == tea.MouseButtonLeft && event.Y == m.height-1 && event.X >= m.width-3 {
		m.help, m.helpTop = true, 0
		return
	}
	switch event.Button {
	case tea.MouseButtonWheelUp:
		m.move(-3)
	case tea.MouseButtonWheelDown:
		m.move(3)
	case tea.MouseButtonLeft:
		if m.showDiff || event.Y < 0 || m.chrome() && event.Y == 0 || event.Y >= m.contentHeight()-1 || event.X < 0 || event.X >= m.width {
			return
		}
		index := m.treeIndex(max(0, event.Y-1))
		if index >= len(m.rows) {
			return
		}
		m.cursor = index
		item := m.selected()
		const doubleClickInterval = 450 * time.Millisecond
		now := time.Now()
		key := item.key()
		if previous == key && now.Sub(m.clickedAt) <= doubleClickInterval {
			if item.file.Path == "" {
				m.toggle(!m.collapsed[key])
			} else {
				m.showDiff = true
			}
			m.clickedFile = ""
			return
		}
		m.clickedFile = key
		m.clickedAt = now
	}
}
