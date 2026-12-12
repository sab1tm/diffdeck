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

var hunk = regexp.MustCompile(`^@@ -([0-9]+)(,[0-9]+)? [+]([0-9]+)(,[0-9]+)? @@`)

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

func (m *model) repositoryLine(item row, marker string, width int, style lipgloss.Style) string {
	name, _ := filepath.Rel(m.root, item.repo.Root)
	if name == "." {
		name = filepath.Base(m.root)
	}
	title := marker + m.icons.repo + " " + clean(filepath.ToSlash(name))
	if item.repo.Err != nil {
		return style.Render(fit(title+"  ! "+clean(item.repo.Err.Error()), width))
	}
	count := "  " + strconv.Itoa(item.count)
	room := width - len(count)
	if room < 8 {
		return style.Render(fit(title, width))
	}
	branch := clean(item.repo.Branch)
	branchWidth := max(room-ansi.StringWidth(title), room/3)
	if branch == "" || branchWidth < 6 {
		return style.Render(fit(title, room) + count)
	}
	titleWidth := room - min(branchWidth, ansi.StringWidth(branch)+4)
	branchLabel := "  [" + ansi.Truncate(branch, room-titleWidth-4, "…") + "]"
	return style.Render(fit(title, titleWidth)) + style.Bold(false).Foreground(branchColor).Render(branchLabel) + style.Render(count)
}

func (m *model) fileLine(item row, width int, style lipgloss.Style) string {
	name := clean(path.Base(item.file.Path))
	plus := "+" + strconv.Itoa(item.file.Added)
	minus := "-" + strconv.Itoa(item.file.Deleted)
	column := 4
	if width < 32 {
		column = 2
	}
	added := style.Foreground(green).Render(fmt.Sprintf(" %*s", column, plus))
	removed := style.Foreground(red).Render(fmt.Sprintf(" %*s", column, minus))
	stats := added + removed
	if item.file.Unknown {
		stats = style.Render(" ±?")
	}
	if width-ansi.StringWidth(stats) < 7 {
		stats = ""
	}
	available := width - ansi.StringWidth(stats)
	indent := strings.Repeat(" ", min(2*item.depth+2, max(0, available-12)))
	if m.icons.nerd && available-len(indent) >= 10 {
		name = fileIcon(name) + " " + name
	}
	return style.Render(fit(indent+name, available)) + stats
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
		return panel.Render(fit("", width))
	}
	item := m.rows[index]
	style := repository
	switch {
	case item.file.Path != "":
		style = panel.Foreground(blue)
		switch item.file.Kind {
		case 'A':
			style = panel.Foreground(green)
		case 'D':
			style = panel.Foreground(red)
		}
	case item.dir != "":
		style = folderStyle
	}
	prefix := ""
	if index == m.cursor {
		style = style.Background(selection)
		if style.Render("x") == "x" {
			prefix = "› "
			width = max(0, width-2)
		}
	}
	if item.file.Path != "" {
		return prefix + m.fileLine(item, width, style)
	}
	marker := "▾ "
	folderIcon := m.icons.open
	if m.collapsed[item.key()] {
		marker = "▸ "
		folderIcon = m.icons.closed
	}
	if item.dir == "" {
		return prefix + m.repositoryLine(item, marker, width, style)
	}
	marker += folderIcon + " "
	indent := strings.Repeat(" ", min(2*item.depth, max(0, width-10)))
	parent := m.rows[item.parent]
	label := clean(strings.TrimPrefix(item.dir, parent.dir+"/")) + "/"
	return prefix + style.Render(fit(indent+marker+tail(label, width-len(indent)-ansi.StringWidth(marker)), width))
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
		footer = "Esc tree  ↑/↓ change  PgUp/PgDn scroll  ←/→ pan  q quit"
		if len(m.patch.changes) > 0 {
			counter := fmt.Sprintf("  %d/%d", m.active+1, len(m.patch.changes))
			if m.active < 0 {
				counter = fmt.Sprintf("  %d changes", len(m.patch.changes))
			}
			if m.width > len(counter)+10 {
				header = fit(tail(clean(current.file.Path), m.width-len(counter)), m.width-len(counter)) + counter
			}
		}
		if m.patch.truncated {
			footer = "Esc tree  Diff truncated  ↑/↓ change"
		}
	}
	if m.data.Status != "" {
		footer = clean(m.data.Status) + "  " + footer
	}
	var screen strings.Builder
	if m.height > 1 {
		screen.WriteString(heading.Render(fit(header, m.width)))
		screen.WriteByte('\n')
	}
	for y := 0; y < m.height-2; y++ {
		var line string
		switch {
		case !m.showDiff && len(m.rows) == 0 && y == 0:
			line = panel.Render(fit("No changes", m.width))
			if m.hiddenCount > 0 {
				line = panel.Render(fit("All changes hidden · f show all", m.width))
			}
		case !m.showDiff:
			line = m.treeLine(m.top+y, m.width)
		case m.scroll+y < len(m.patch.lines):
			index := m.scroll + y
			marker := " "
			if m.active >= 0 && m.active < len(m.patch.changes) && m.patch.changes[m.active] == index {
				marker = "›"
			}
			entry := m.patch.lines[index]
			line = background(entry.kind).Foreground(blue).Render(marker) + entry.render(m.width-1, m.offset)
		case len(m.patch.lines) == 0 && y == 0:
			line = editor.Render(fit("Loading…", m.width))
		default:
			line = editor.Render(fit("", m.width))
		}
		screen.WriteString(fit(line, m.width))
		screen.WriteByte('\n')
	}
	screen.WriteString(panel.Render(fit(footer, m.width)))
	return screen.String()
}
