package ui

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"diffdeck/internal/worktree"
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

func compactPath(value string, width int) string {
	if width < 1 {
		return ""
	}
	if ansi.StringWidth(value) <= width {
		return value
	}
	parts := strings.Split(value, "/")
	if len(parts) < 3 {
		return ansi.Truncate(value, width, "…")
	}
	// Keep parts[:left] and parts[right:], growing the narrower side first.
	join := func(left, right int) string {
		return strings.Join(parts[:left], "/") + "/…/" + strings.Join(parts[right:], "/")
	}
	left, right := 1, len(parts)-1
	for left < right {
		nextLeft, nextRight := left, right
		if ansi.StringWidth(strings.Join(parts[:left], "/")) <= ansi.StringWidth(strings.Join(parts[right:], "/")) {
			nextLeft++
		} else {
			nextRight--
		}
		if ansi.StringWidth(join(nextLeft, nextRight)) > width {
			break
		}
		left, right = nextLeft, nextRight
	}
	if result := join(left, right); ansi.StringWidth(result) <= width {
		return result
	}
	return ansi.Truncate(value, width, "…")
}

// repoName is the repository label shown in the tree and header.
func repoName(repo *worktree.Snapshot) string {
	return filepath.Base(repo.Root)
}

func fileCount(n int) string {
	if n == 1 {
		return "1 file"
	}
	return strconv.Itoa(n) + " files"
}

func (m *model) repositoryLine(item row, width int, style lipgloss.Style, pinned bool) string {
	title := m.icons.repo + " " + clean(repoName(item.repo))
	if item.repo.Err != nil {
		return style.Render(fit(title+"  ! "+clean(item.repo.Err.Error()), width))
	}
	count := "  " + fileCount(item.count)
	if width < 25 {
		count = "  " + strconv.Itoa(item.count)
	}
	if width-len(count) < 6 {
		return style.Render(fit(title, width))
	}
	room := width - len(count)
	branch := ""
	if !pinned && item.repo.Branch != "" && room-ansi.StringWidth(title) > 5 {
		branch = "  [" + ansi.Truncate(clean(item.repo.Branch), room-ansi.StringWidth(title)-4, "…") + "]"
	}
	return style.Render(fit(title, room-ansi.StringWidth(branch))) + style.Bold(false).Foreground(branchColor).Render(branch) + style.Bold(false).Render(count)
}

func (m *model) rowStats(counts worktree.Counts, style lipgloss.Style, width int, selected bool) string {
	if m.width < 45 && !selected {
		return ""
	}
	stats := lineCounts(counts, style, width)
	if width-ansi.StringWidth(stats) < 10 {
		return ""
	}
	return stats
}

func (m *model) fileLine(item row, width int, style lipgloss.Style) string {
	name := clean(path.Base(item.file.Path))
	if m.icons.nerd && width >= 10 {
		glyph, color := fileIcon(name)
		return style.Foreground(color).Render("  "+glyph+" ") + style.Render(fit(name, width-4))
	}
	return style.Render(fit("  "+name, width))
}

func lineCounts(counts worktree.Counts, style lipgloss.Style, width int) string {
	if counts.Unknown {
		return style.Render(" ±?")
	}
	column := 4
	if width < 32 {
		column = 2
	}
	plus, minus := "", ""
	if counts.Added > 0 {
		plus = "+" + strconv.Itoa(counts.Added)
	}
	if counts.Deleted > 0 {
		minus = "-" + strconv.Itoa(counts.Deleted)
	}
	if plus == "" && minus == "" {
		return ""
	}
	return style.Foreground(addCount).Render(fmt.Sprintf(" %*s", column, plus)) + style.Foreground(delCount).Render(fmt.Sprintf(" %*s", column, minus))
}

func (m *model) selectedPath(item row) string {
	if item.repo == nil {
		return "Changes"
	}
	return clean(path.Join(repoName(item.repo), item.dir, item.file.Path))
}

func (m *model) treeHeader(item row) string {
	if item.repo == nil {
		return heading.Render(fit("Changes", m.width))
	}
	branch := clean(item.repo.Branch)
	if branch != "" {
		icon := "⎇"
		if m.icons.nerd {
			icon = "\ue0a0"
		}
		branch = "   " + icon + " " + branch
	}
	label := m.selectedPath(item)
	if branch != "" && (item.parent < 0 || ansi.StringWidth(branch)+ansi.StringWidth(label)+2 > m.width) {
		label = ""
	}
	room := max(0, m.width-ansi.StringWidth(label))
	return statusStyle.Foreground(branchColor).Render(fit(branch, room)) + statusStyle.Render(fit(tail(label, m.width), m.width-room))
}

func (m *model) emptyLine(y int) string {
	title := "✓ Working tree clean"
	detail := fmt.Sprintf("Watching %d repositories", len(m.data.Repos))
	if len(m.data.Repos) == 1 {
		detail = "Watching 1 repository"
	}
	if len(m.data.Repos) == 0 {
		title = "No repositories found"
		detail = "Watching for repositories"
	}
	if m.hiddenCount > 0 {
		title = "No visible changes"
		detail += fmt.Sprintf(" · %d hidden", m.hiddenCount)
	}
	if m.data.Status != "" {
		title = clean(m.data.Status)
		detail = ""
	}
	center := max(0, (m.height-4)/2)
	text := ""
	style := panel
	switch y {
	case center:
		text = title
		style = heading
	case center + 1:
		text = detail
	}
	pad := strings.Repeat(" ", max(0, (m.width-ansi.StringWidth(text))/2))
	return style.Render(fit(pad+text, m.width))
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
	selected := index == m.cursor
	recent := item.file.Path != "" && m.isRecent(item)
	bar, accent := " ", blue
	if recent {
		style = style.Background(lipgloss.Color("#203C3E"))
	}
	if selected {
		bar = "▏"
		style = style.Background(selection)
		if m.blurred {
			style = style.Background(lipgloss.Color("#191F29"))
			accent = muted
		} else if recent {
			style = style.Background(lipgloss.Color("#294852"))
		}
	}
	prefix := style.Foreground(accent).Render(bar)
	width--
	collapsed := m.collapsed[item.key()]
	stats := ""
	if item.file.Path != "" {
		stats = m.rowStats(item.file.Counts, style, width, selected)
	} else if item.dir != "" && collapsed {
		stats = m.rowStats(item.totals, style, width, selected)
	}
	width -= ansi.StringWidth(stats)
	maxIndent := 12
	if m.width <= 70 {
		maxIndent = 8
	}
	indent := min(2*item.depth, maxIndent, max(0, width-14))
	prefix += style.Render(strings.Repeat(" ", indent))
	width -= indent
	if item.file.Path != "" {
		return prefix + m.fileLine(item, width, style) + stats
	}
	marker, icon := "▾ ", m.icons.open
	if collapsed {
		marker, icon = "▸ ", m.icons.closed
	}
	prefix += style.Bold(false).Foreground(muted).Render(marker)
	width -= 2
	if item.dir == "" {
		return prefix + m.repositoryLine(item, width, style, m.height > 3 && index == m.treeIndex(0))
	}
	prefix += style.Render(icon + " ")
	width -= ansi.StringWidth(icon) + 1
	label := clean(strings.TrimPrefix(item.dir, m.rows[item.parent].dir+"/"))
	label = compactPath(label, width)
	var line strings.Builder
	line.WriteString(prefix)
	for i, part := range strings.Split(label, "/") {
		if i > 0 {
			line.WriteString(style.Foreground(muted).Render("/"))
		}
		if part == "…" {
			line.WriteString(style.Foreground(muted).Render(part))
		} else {
			line.WriteString(style.Render(part))
		}
	}
	line.WriteString(style.Render(strings.Repeat(" ", max(0, width-ansi.StringWidth(label)))))
	return line.String() + stats
}

func (m *model) View() string {
	if m.height < 1 || m.width < 1 {
		return ""
	}
	current := m.selected()
	if m.help {
		return m.helpView()
	}
	header := ""
	footer := m.statusBar()
	pinned := !m.showDiff && len(m.rows) > 0 && m.height > 3
	if pinned {
		header = fit(m.treeLine(m.treeIndex(0), m.width), m.width)
	} else if !m.showDiff {
		header = m.treeHeader(current)
	} else {
		header = tail(clean(current.file.Path), m.width)
		if len(m.patch.changes) > 0 {
			counter := fmt.Sprintf("  %d/%d", m.active+1, len(m.patch.changes))
			if m.active < 0 {
				counter = fmt.Sprintf("  %d changes", len(m.patch.changes))
			}
			if m.width > len(counter)+10 {
				header = fit(tail(clean(current.file.Path), m.width-len(counter)), m.width-len(counter)) + counter
			}
		}
		header = heading.Render(fit(header, m.width))
	}
	var screen strings.Builder
	if m.height > 1 {
		screen.WriteString(header)
		screen.WriteByte('\n')
	}
	for y := 0; y < m.height-2; y++ {
		var line string
		switch {
		case !m.showDiff && len(m.rows) == 0:
			line = m.emptyLine(y)
		case pinned && y == 0:
			item := m.rows[m.treeIndex(0)]
			if item.repo == current.repo {
				item = current
			}
			line = m.treeHeader(item)
		case !m.showDiff:
			line = fit(m.treeLine(m.treeIndex(y), m.width), m.width)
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
		screen.WriteString(line)
		screen.WriteByte('\n')
	}
	screen.WriteString(footer)
	return screen.String()
}
