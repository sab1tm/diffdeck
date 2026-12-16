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

func (m *model) branchIcon() string {
	if m.icons.nerd {
		return "\ue0a0"
	}
	return "⎇"
}

func (m *model) repositoryLine(item row, width int, style lipgloss.Style) string {
	icon := style.Foreground(mint).Render(m.icons.repo + " ")
	width -= lipgloss.Width(icon)
	name := clean(repoName(item.repo))
	if item.repo.Err != nil {
		return icon + style.Render(fit(name+"  ! "+clean(item.repo.Err.Error()), width))
	}
	count := fileCount(item.count)
	if width < 25 {
		count = strconv.Itoa(item.count)
	}
	count = style.Bold(false).Foreground(lilac).Background(lipgloss.Color("#302B48")).Padding(0, 1).Render(count) + style.Render(" ")
	room := width - lipgloss.Width(count)
	if room < 6 {
		return icon + style.Render(fit(name, width))
	}
	branch := ""
	if free := room - ansi.StringWidth(name) - 3; free >= 4 {
		branch = "  " + ansi.Truncate(m.branchIcon()+" "+clean(item.repo.Branch), free, "…") + " "
	}
	return icon + style.Render(fit(name, room-ansi.StringWidth(branch))) + style.Bold(false).Foreground(lilac).Render(branch) + count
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

// treeHeader shows the branch of item's repository and, if asked, the path of item.
func (m *model) treeHeader(item row, withPath bool) string {
	if item.repo == nil {
		return branchBar.Render(fit("   Changes", m.width))
	}
	branch := "   " + m.branchIcon() + " " + clean(item.repo.Branch)
	label := ""
	if withPath && item.parent >= 0 {
		label = m.selectedPath(item) + " "
		if ansi.StringWidth(branch)+ansi.StringWidth(label)+2 > m.width {
			label = ""
		}
	}
	room := max(0, m.width-ansi.StringWidth(label))
	return branchBar.Render(fit(branch, room)) + branchBar.Foreground(slate).Render(label)
}

func (m *model) emptyMessage() (string, string) {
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
	return title, detail
}

// emptyView centers the empty-tree message in height lines.
func (m *model) emptyView(height int) []string {
	title, detail := m.emptyMessage()
	box := lipgloss.JoinVertical(lipgloss.Center,
		heading.Foreground(mint).Render(ansi.Truncate(title, m.width, "…")),
		panel.Foreground(slate).Render(ansi.Truncate(detail, m.width, "…")))
	if framed := card.Render(box); lipgloss.Width(framed) <= m.width && lipgloss.Height(framed) <= height {
		box = framed
	}
	lines := strings.Split(lipgloss.Place(m.width, height, lipgloss.Center, lipgloss.Center, box, lipgloss.WithWhitespaceBackground(ink)), "\n")
	return lines[:min(len(lines), height)]
}

// rowStyle returns the style of a tree row and the color of its selection bar.
func (m *model) rowStyle(item row, selected, recent bool) (lipgloss.Style, lipgloss.Color) {
	style := panel
	switch {
	case item.parent < 0:
		style = repository
	case item.dir != "":
		style = folderStyle
	case item.file.Kind == 'A':
		style = panel.Foreground(lipgloss.Color("#80D3AE"))
	case item.file.Kind == 'D':
		style = panel.Foreground(coral)
	default:
		style = panel.Foreground(lipgloss.Color("#8DBBFF"))
	}
	if recent {
		style = style.Background(lipgloss.Color("#163630"))
	}
	switch {
	case !selected:
		return style, slate
	case m.blurred:
		return style.Background(lipgloss.Color("#1D2935")), slate
	case recent:
		return style.Background(lipgloss.Color("#21504A")).Bold(true), mint
	}
	return style.Background(lipgloss.Color("#223552")).Bold(true), mint
}

func (m *model) treeLine(index, width int) string {
	if index >= len(m.rows) {
		return panel.Render(fit("", width))
	}
	item := m.rows[index]
	selected := index == m.cursor
	recent := item.file.Path != "" && m.isRecent(item)
	style, accent := m.rowStyle(item, selected, recent)
	bar := " "
	if selected {
		bar = "▌"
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
		return prefix + m.repositoryLine(item, width, style)
	}
	prefix += style.Foreground(lipgloss.Color("#82ACC9")).Render(icon + " ")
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

// chrome reports whether the screen has room for the title bar and the path line.
func (m *model) chrome() bool {
	return m.width >= 24 && m.height >= 8
}

// contentHeight is the height the tree layout gets. The title bar and the path
// line take two rows, and the branch line under the pinned repository is dropped.
func (m *model) contentHeight() int {
	if m.chrome() && !m.showDiff && len(m.rows) > 0 {
		return m.height - 1
	}
	return m.height
}

func (m *model) View() string {
	if m.height < 1 || m.width < 1 {
		return ""
	}
	if m.help {
		return m.helpView()
	}
	var lines []string
	switch {
	case m.showDiff:
		if m.height > 1 {
			lines = append(lines, m.titleBar())
		}
		for y := 0; y < m.height-2; y++ {
			lines = append(lines, m.diffLine(y))
		}
	case len(m.rows) == 0:
		if m.chrome() {
			lines = append(lines, m.titleBar())
		}
		lines = append(lines, m.emptyView(m.height-1-len(lines))...)
	default:
		lines = m.treeView()
	}
	return strings.Join(append(lines, m.footer()), "\n")
}

// treeView renders every line above the footer: the title bar, the pinned
// repository with its branch, the tree rows and the path of the selection.
func (m *model) treeView() []string {
	var lines []string
	chrome := m.chrome()
	if chrome {
		lines = append(lines, m.titleBar())
	}
	current := m.selected()
	height := m.contentHeight()
	pinned := height > 3
	if height > 1 {
		if pinned {
			lines = append(lines, fit(m.treeLine(m.treeIndex(0), m.width), m.width))
		} else {
			lines = append(lines, m.treeHeader(current, true))
		}
	}
	for y := 0; y < height-2; y++ {
		if pinned && y == 0 {
			if chrome {
				continue
			}
			item := m.rows[m.treeIndex(0)]
			if item.repo == current.repo {
				item = current
			}
			lines = append(lines, m.treeHeader(item, !chrome))
			continue
		}
		lines = append(lines, fit(m.treeLine(m.treeIndex(y), m.width), m.width))
	}
	if chrome {
		label := m.selectedPath(current)
		if ansi.StringWidth(label) > m.width-2 {
			label = compactPath(label, m.width-2)
			if strings.HasSuffix(label, "…") {
				label = tail(m.selectedPath(current), m.width-2)
			}
		}
		lines = append(lines, statusStyle.Render(fit(" "+label, m.width)))
	}
	return lines
}

func (m *model) diffLine(y int) string {
	index := m.scroll + y
	if index >= len(m.patch.lines) {
		if len(m.patch.lines) == 0 && y == 0 {
			return editor.Foreground(slate).Render(fit(" Loading…", m.width))
		}
		return editor.Render(fit("", m.width))
	}
	entry := m.patch.lines[index]
	marker, color := " ", blue
	switch entry.kind {
	case '+':
		marker, color = "▎", mint
	case '-':
		marker, color = "▎", coral
	}
	if m.active >= 0 && m.active < len(m.patch.changes) && m.patch.changes[m.active] == index {
		marker, color = "›", blue
	}
	return background(entry.kind).Foreground(color).Render(marker) + entry.render(m.width-1, m.offset)
}
