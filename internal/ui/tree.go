package ui

import (
	"os"
	"path"
	"strings"

	"diffdeck/internal/worktree"
)

type treeIcons struct {
	repo, open, closed string
	nerd               bool
}

func terminalIcons() treeIcons {
	if os.Getenv("REX_BLOCK") != "" || strings.EqualFold(os.Getenv("TERM_PROGRAM"), "rex") {
		return treeIcons{nerd: true, repo: "\ue702", open: "\uf07c", closed: "\uf07b"}
	}
	return treeIcons{repo: "⎇", open: "▱", closed: "▰"}
}

type row struct {
	repo          *worktree.Snapshot
	file          worktree.Change
	dir           string
	depth, parent int
	count         int
	totals        worktree.Counts
}

func (r row) key() string {
	if r.repo == nil {
		return ""
	}
	return r.repo.Root + "\x00" + r.dir + "\x00" + r.file.Path
}

func filters() map[string]bool {
	names := map[string]bool{".idea": true, "node_modules": true, ".DS_Store": true}
	for _, name := range strings.Split(os.Getenv("DIFFDECK_HIDE"), ",") {
		if name = strings.TrimSpace(name); name != "" {
			names[name] = true
		}
	}
	return names
}

func (m *model) hidden(name string) bool {
	if !m.filter {
		return false
	}
	for part := range strings.SplitSeq(name, "/") {
		// "._name" files are macOS AppleDouble metadata left by copying from a Mac.
		if m.exclude[part] || strings.HasPrefix(part, "._") {
			return true
		}
	}
	return false
}

type folder struct {
	totals   worktree.Counts
	dir      string
	children []*folder
	byName   map[string]*folder
	files    []worktree.Change
}

func (f *folder) insert(file worktree.Change) {
	for part := range strings.SplitSeq(path.Dir(file.Path), "/") {
		if part == "." {
			break
		}
		if f.byName == nil {
			f.byName = map[string]*folder{}
		}
		child := f.byName[part]
		if child == nil {
			child = &folder{dir: path.Join(f.dir, part)}
			f.byName[part] = child
			f.children = append(f.children, child)
		}
		f = child
		f.totals.Added += file.Added
		f.totals.Deleted += file.Deleted
		f.totals.Unknown = f.totals.Unknown || file.Unknown
	}
	f.files = append(f.files, file)
}

func (m *model) appendFolder(f *folder, item row) {
	for f.dir != "" && len(f.files) == 0 && len(f.children) == 1 {
		f = f.children[0]
	}
	item.dir = f.dir
	item.totals = f.totals
	index := len(m.rows)
	m.rows = append(m.rows, item)
	if m.collapsed[item.key()] {
		return
	}
	child := row{repo: item.repo, depth: item.depth + 1, parent: index}
	for _, sub := range f.children {
		m.appendFolder(sub, child)
	}
	for _, file := range f.files {
		child.file = file
		m.rows = append(m.rows, child)
	}
}

func (m *model) rebuild(previous row) {
	m.rows = nil
	m.hiddenCount = 0
	m.files = 0
	m.totals = worktree.Counts{}
	for _, repo := range m.data.Repos {
		var root folder
		item := row{repo: repo, parent: -1}
		for _, file := range repo.Changes {
			if m.hidden(file.Path) {
				m.hiddenCount++
				continue
			}
			root.insert(file)
			item.count++
			m.files++
			m.totals.Added += file.Added
			m.totals.Deleted += file.Deleted
			m.totals.Unknown = m.totals.Unknown || file.Unknown
		}
		if item.count > 0 || repo.Err != nil {
			m.appendFolder(&root, item)
		}
	}
	if len(m.rows) == 0 {
		m.cursor = 0
		m.showDiff = false
		return
	}
	key := previous.key()
	for i, item := range m.rows {
		if item.key() == key {
			m.cursor = i
			return
		}
	}
	m.cursor = min(m.cursor, len(m.rows)-1)
	for i := m.cursor; i < len(m.rows); i++ {
		if m.rows[i].file.Path != "" {
			m.cursor = i
			return
		}
	}
	for i := m.cursor; i >= 0; i-- {
		if m.rows[i].file.Path != "" {
			m.cursor = i
			return
		}
	}

	m.showDiff = false
}

func (m *model) toggle(left bool) {
	current := m.selected()
	if current.repo == nil {
		return
	}
	if left && (current.file.Path != "" || m.collapsed[current.key()]) && current.parent >= 0 {
		current = m.rows[current.parent]
	}
	if current.file.Path != "" {
		return
	}
	if left {
		m.collapsed[current.key()] = true
	} else {
		delete(m.collapsed, current.key())
	}
	m.rebuild(current)
}

func (m *model) activate() {
	item := m.selected()
	if item.file.Path != "" {
		m.showDiff = true
	} else if item.repo != nil {
		m.toggle(!m.collapsed[item.key()])
	}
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
