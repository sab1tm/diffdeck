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
		return "! " + name + "  " + clean(item.repo.Err.Error())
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

func (m *model) View() string {
	if m.height < 1 || m.width < 1 {
		return ""
	}
	current := m.selected()
	header := m.treeHeader(current, m.width)
	footer := "Enter diff  ←/→ folders  f filter  q quit"
	if m.filter && m.hiddenCount > 0 {
		footer = fmt.Sprintf("Enter diff  f show %d hidden  ←/→ folders  q quit", m.hiddenCount)
	}
	if current.file.Path == "" && current.repo != nil {
		footer = "Enter toggle  f filter  q quit"
	}
	if m.showDiff {
		header = tail(clean(current.file.Path), m.width)
		footer = "Esc tree  ←/→ scroll  q quit"
		if m.patch.truncated {
			footer = "Esc tree  Diff truncated  q quit"
		}
	}
	if m.data.Status != "" {
		footer = clean(m.data.Status) + "  " + footer
	}
	var screen strings.Builder
	if m.height > 1 {
		screen.WriteString(accent.Render(fit(header, m.width)))
		screen.WriteByte('\n')
	}
	for y := 0; y < m.height-2; y++ {
		var line string
		switch {
		case !m.showDiff && len(m.rows) == 0 && y == 0:
			line = "No changes"
			if m.hiddenCount > 0 {
				line = "All changes hidden · f show all"
			}
		case !m.showDiff:
			line = m.treeLine(m.top+y, m.width)
		case m.scroll+y < len(m.patch.lines):
			line = m.patch.lines[m.scroll+y].render(m.width, m.offset)
		case len(m.patch.lines) == 0 && y == 0:
			line = "Loading…"
		}
		screen.WriteString(fit(line, m.width))
		screen.WriteByte('\n')
	}
	screen.WriteString(fit(footer, m.width))
	return screen.String()
}
