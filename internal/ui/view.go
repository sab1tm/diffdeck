package ui

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

var (
	added     = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	removed   = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	accent    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	highlight = lipgloss.NewStyle().Reverse(true)
	hunk      = regexp.MustCompile(`^@@ -([0-9]+)(,[0-9]+)? [+]([0-9]+)(,[0-9]+)? @@`)
)

func clean(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, strings.ReplaceAll(text, "\t", "    "))
}

func fit(text string, width int) string {
	if width <= 0 {
		return ""
	}
	text = ansi.Truncate(text, width, "…")
	return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
}

func tail(text string, width int) string {
	if width < 1 {
		return ""
	}
	if excess := ansi.StringWidth(text) - width; excess > 0 {
		return ansi.TruncateLeft(text, excess+1, "…")
	}
	return text
}

func (m *model) groupLabel(item row, width int) string {
	name, _ := filepath.Rel(m.root, item.repo.Root)
	if name == "." {
		name = filepath.Base(m.root)
	}
	name = clean(filepath.ToSlash(name))
	if item.repo.Err != nil {
		return "! " + name
	}
	count := strconv.Itoa(item.count)
	branch := clean(item.repo.Branch)
	if ansi.StringWidth(name+" "+branch+" "+count) <= width {
		name += " " + branch
	}
	return fit(name, max(0, width-len(count)-1)) + " " + count
}

func (m *model) treeHeader(item row, width int) string {
	header := "Changes"
	if !m.focusDiff {
		header = "› " + header
	}
	if item.repo == nil || item.repo.Err != nil {
		return header
	}
	for item.parent >= 0 {
		item = m.rows[item.parent]
	}
	stats := fmt.Sprintf("+%d -%d", item.totals.Added, item.totals.Deleted)
	if item.totals.Unknown {
		stats = "±?"
	}
	if ansi.StringWidth(header+" "+stats) > width {
		return stats
	}
	return fit(header, width-ansi.StringWidth(stats)) + stats
}

func (m *model) treeLine(index, width int) string {
	if index >= len(m.rows) {
		return fit("", width)
	}
	item := m.rows[index]
	indent := strings.Repeat(" ", min(item.depth, max(0, width-9)))
	marker := "▾ "
	if m.collapsed[item.key()] {
		marker = "▸ "
	}
	style := accent
	available := width - len(indent) - 2
	var label string
	switch {
	case item.file.Path != "":
		marker = string(item.file.Kind) + " "
		label = tail(clean(path.Base(item.file.Path)), available)
		switch item.file.Kind {
		case 'A':
			style = added
		case 'D':
			style = removed
		default:
			style = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
		}
	case item.dir != "":
		parent := m.rows[item.parent]
		label = tail(clean(strings.TrimPrefix(item.dir, parent.dir+"/")), available)
	default:
		label = m.groupLabel(item, available)
	}
	if index == m.cursor {
		return highlight.Render(fit(indent+marker+label, width))
	}
	if item.file.Path != "" {
		return fit(indent+style.Render(marker)+label, width)
	}
	return style.Render(fit(indent+marker+label, width))
}

func (m *model) diffWidth() int {
	if m.full || m.width < 2 {
		return m.width
	}
	return m.width - min(36, max(12, m.width/3), m.width/2) - 1
}

func (m *model) View() string {
	if m.height < 1 || m.width < 1 {
		return ""
	}
	left := max(0, m.width-m.diffWidth()-1)
	current := m.selected()
	title := "No changes"
	if current.repo != nil {
		title = clean(current.file.Path)
		if title == "" {
			title = clean(filepath.Base(current.repo.Root))
			if current.dir != "" {
				title = clean(current.dir)
			}
		}
	}
	header := m.treeHeader(current, left)
	if m.focusDiff && ansi.StringWidth(title)+2 <= m.diffWidth() {
		title = "› " + title
	}
	var screen strings.Builder
	for y := 0; y < m.height-1; y++ {
		right := m.width
		if left > 0 {
			right -= left + 1
			if y == 0 {
				screen.WriteString(accent.Render(fit(header, left)))
			} else {
				screen.WriteString(m.treeLine(m.top+y-1, left))
			}
			screen.WriteString("│")
		}
		line := ""
		index := m.scroll + y - 1
		switch {
		case y == 0:
			line = accent.Render(tail(title, right))
		case current.repo != nil && current.repo.Err != nil && y == 1:
			line = clean(current.repo.Err.Error())
		case index < len(m.patch.lines):
			line = m.patch.lines[index].render(right, m.offset)
		case current.file.Path != "" && len(m.patch.lines) == 0 && y == 1:
			line = "Loading…"
		}
		screen.WriteString(fit(line, right))
		screen.WriteByte('\n')
	}
	footer := "Tab focus  Enter expand  q quit"
	if m.full {
		footer = "Esc back  q quit"
	}
	if m.filter {
		footer = fmt.Sprintf("f show all (%d hidden)  ", m.hiddenCount) + footer
	} else {
		footer = "f filter  " + footer
	}
	if m.focusDiff {
		footer = "←/→ scroll  " + footer
	}
	if m.data.Status != "" {
		footer = clean(m.data.Status)
	}
	if m.patch.truncated {
		footer = "Diff truncated  " + footer
	}
	screen.WriteString(fit(footer, m.width))
	return screen.String()
}
