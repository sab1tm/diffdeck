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
	left := []string{parts[0]}
	right := []string{parts[len(parts)-1]}
	leftIndex, rightIndex := 1, len(parts)-2
	for leftIndex <= rightIndex {
		candidateLeft := append([]string(nil), left...)
		candidateRight := append([]string(nil), right...)
		if ansi.StringWidth(strings.Join(left, "/")) <= ansi.StringWidth(strings.Join(reverse(right), "/")) {
			candidateLeft = append(candidateLeft, parts[leftIndex])
			if ansi.StringWidth(strings.Join(candidateLeft, "/")+"/…/"+strings.Join(reverse(candidateRight), "/")) > width {
				break
			}
			left = candidateLeft
			leftIndex++
		} else {
			candidateRight = append(candidateRight, parts[rightIndex])
			if ansi.StringWidth(strings.Join(candidateLeft, "/")+"/…/"+strings.Join(reverse(candidateRight), "/")) > width {
				break
			}
			right = candidateRight
			rightIndex--
		}
	}
	result := strings.Join(left, "/") + "/…/" + strings.Join(reverse(right), "/")
	if ansi.StringWidth(result) <= width {
		return result
	}
	return ansi.Truncate(value, width, "…")
}

func reverse(values []string) []string {
	result := make([]string, len(values))
	for i := range values {
		result[len(values)-1-i] = values[i]
	}
	return result
}

func (m *model) repositoryLine(item row, marker string, width int, style lipgloss.Style) string {
	name, _ := filepath.Rel(m.root, item.repo.Root)
	if name == "." {
		name = filepath.Base(m.root)
	}
	name = filepath.Base(name)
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
	stats := lineCounts(item.file.Counts, style, width)
	if width-ansi.StringWidth(stats) < 7 {
		stats = ""
	}
	available := width - ansi.StringWidth(stats)
	indent := min(item.depth, min(6, max(0, available-12)))
	prefix := style.Render(strings.Repeat(" ", indent))
	available -= indent
	if m.icons.nerd && available >= 10 {
		glyph, color := fileIcon(name)
		prefix += style.Foreground(color).Render("  " + glyph + " ")
		available -= 4
	} else if available >= 4 {
		prefix += style.Render("  ")
		available -= 2
	}
	return prefix + style.Render(fit(name, available)) + stats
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
	return style.Foreground(green).Render(fmt.Sprintf(" %*s", column, plus)) + style.Foreground(red).Render(fmt.Sprintf(" %*s", column, minus))
}

func (m *model) selectedPath(item row) string {
	if item.repo == nil {
		return "Changes"
	}
	repo, _ := filepath.Rel(m.root, item.repo.Root)
	if repo == "." {
		repo = filepath.Base(m.root)
	}
	if item.file.Path != "" {
		return filepath.ToSlash(filepath.Join(filepath.Base(repo), item.file.Path))
	}
	if item.dir != "" {
		return filepath.ToSlash(filepath.Join(filepath.Base(repo), item.dir))
	}
	return filepath.Base(repo)
}

func (m *model) treeHeader(item row) string {
	title := m.selectedPath(item)
	if m.files > 0 {
		title += fmt.Sprintf(" · %d file", m.files)
		if m.files != 1 {
			title += "s"
		}
	}
	stats := lineCounts(m.totals, heading, m.width)
	room := m.width - ansi.StringWidth(stats)
	if room < 7 {
		return heading.Render(fit(title, m.width))
	}
	if room < ansi.StringWidth(title) {
		title = "Changes"
	}
	return heading.Render(fit(title, room)) + stats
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
	prefix := ""
	if index == m.cursor {
		style = style.Background(selection)
		if style.Render("x") == "x" {
			prefix = "› "
			width = max(0, width-2)
		}
	}
	if item.file.Path != "" {
		if m.isRecent(item) {
			style = style.Background(lipgloss.Color("#203C3E"))
			if index == m.cursor {
				style = style.Background(lipgloss.Color("#365673")).Bold(true)
			}
		}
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
	indent := min(item.depth, min(6, max(0, width-10)))
	prefix += style.Render(strings.Repeat(" ", indent))
	width -= indent
	parent := m.rows[item.parent]
	label := clean(strings.TrimPrefix(item.dir, parent.dir+"/"))
	return prefix + style.Render(fit(marker+compactPath(label, width-ansi.StringWidth(marker)), width))
}

func (m *model) View() string {
	if m.height < 1 || m.width < 1 {
		return ""
	}
	current := m.selected()
	header := m.treeHeader(current)
	footer := "Enter diff  ←/→ folders  f filter  q quit"
	if m.filter && m.hiddenCount > 0 {
		footer = fmt.Sprintf("Enter diff  f show %d hidden  ←/→ folders  q quit", m.hiddenCount)
	}
	if current.file.Path == "" && current.repo != nil {
		footer = "Enter toggle  f filter  q quit"
	}
	if len(m.rows) == 0 {
		footer = "q quit"
		if m.hiddenCount > 0 {
			footer = "f show hidden  q quit"
		}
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
		header = heading.Render(fit(header, m.width))
	}
	if m.data.Status != "" && len(m.rows) > 0 {
		footer = clean(m.data.Status) + "  " + footer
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
		case !m.showDiff:
			line = m.treeLine(m.treeIndex(y), m.width)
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
