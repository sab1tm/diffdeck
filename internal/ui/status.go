package ui

import (
	"fmt"
	"strconv"
	"strings"

	"diffdeck/internal/worktree"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// fill cuts a styled line to width and pads it with style.
func fill(line string, width int, style lipgloss.Style) string {
	line = ansi.Truncate(line, width, "")
	return line + style.Render(strings.Repeat(" ", max(0, width-ansi.StringWidth(line))))
}

func (m *model) titleBar() string {
	tag := badge.Render("◈ DiffDeck")
	var title, right string
	if m.showDiff {
		tag = badge.Background(lilac).Render("DIFF")
		title = clean(m.selected().file.Path)
		right = totalsBar(m.selected().file.Counts, 0, 0)
	} else {
		title = fileCount(m.files)
		if len(m.rows) > 0 && m.rows[m.treeIndex(0)].count == m.files {
			title = "Changes"
		}
		right = totalsBar(m.totals, m.width-lipgloss.Width(tag+title)-2, min(18, m.width/5))
	}
	room := m.width - lipgloss.Width(tag+right)
	if room < 4 {
		right = ""
		room = m.width - lipgloss.Width(tag)
	}
	if m.showDiff {
		title = tail(title, room-2)
	} else if room < lipgloss.Width(title)+2 {
		title = ""
	}
	return fill(tag+barStyle.Render(fit("  "+title, room))+right, m.width, barStyle)
}

// totalsBar shows added and deleted line counts, with a proportion bar of n
// cells when room allows.
func totalsBar(c worktree.Counts, room, n int) string {
	a, d := c.Added, c.Deleted
	if c.Unknown {
		return barStyle.Render(" ±? ")
	}
	if a+d == 0 {
		return ""
	}
	counts := ""
	if a > 0 {
		counts = barStyle.Foreground(mint).Render(fmt.Sprintf(" +%d ", a))
	}
	if d > 0 {
		counts += barStyle.Foreground(coral).Render(fmt.Sprintf(" −%d ", d))
	}
	if n == 0 || room-lipgloss.Width(counts)-n < 4 {
		return counts
	}
	plus := (a*n + (a+d)/2) / (a + d)
	if a > 0 && d > 0 {
		plus = max(1, min(n-1, plus))
	}
	return barStyle.Foreground(mint).Render(strings.Repeat("━", plus)) + barStyle.Foreground(coral).Render(strings.Repeat("━", n-plus)) + counts
}

// footer uses the screen background: Rex extends the last row's color into
// the window padding, which would make a colored bar look top-heavy.
func (m *model) footer() string {
	footStyle := panel.Foreground(slate)
	key := func(k, label string) string {
		return footStyle.Foreground(mint).Bold(true).Render(" "+k) + footStyle.Render(" "+label+" ")
	}
	left, right := "", footStyle.Foreground(lilac).Bold(true).Render(" ? ")
	if m.showDiff {
		left = key("esc", "tree")
		if m.width >= 36 && len(m.patch.changes) > 0 {
			left += key("↑↓", "change")
		}
		if m.patch.truncated {
			left = footStyle.Foreground(coral).Render(" Diff truncated ")
		}
	} else {
		if m.hiddenCount > 0 {
			right = key("f", strconv.Itoa(m.hiddenCount)+" hidden") + right
		} else if !m.filter {
			right = key("f", "showing all") + right
		}
		if !m.chrome() {
			left = footStyle.Render(" "+fileCount(m.files)) + lineCounts(m.totals, footStyle, m.width) + footStyle.Render(" ")
		} else if len(m.rows) > 0 {
			action := "diff"
			if m.selected().file.Path == "" {
				action = "toggle"
			}
			left = key("↵", action)
		}
		if lipgloss.Width(left+right) > m.width {
			left = ""
		}
	}
	if m.data.Status != "" && len(m.rows) > 0 {
		left = footStyle.Foreground(coral).Render(" " + clean(m.data.Status) + " ")
	}
	room := max(0, m.width-lipgloss.Width(right))
	if room == 0 {
		return fill(right, m.width, footStyle)
	}
	return fill(ansi.Truncate(left, room, "…"), room, footStyle) + right
}

var shortcuts = []string{
	"Tree",
	"↑ ↓       Select",
	"← →       Fold / expand",
	"Enter     Open / toggle",
	"2 clicks  Open / toggle",
	"f         Toggle hidden",
	"",
	"Diff",
	"↑ ↓       Jump to change",
	"← →       Pan",
	"Esc       Back to tree",
	"",
	"PgUp/Dn   Scroll",
	"Wheel     Scroll",
	"q         Quit",
}

func helpLine(line string) string {
	if line == "Tree" || line == "Diff" {
		return panel.Bold(true).Foreground(lilac).Render(line)
	}
	i := strings.Index(line, "  ")
	if i < 0 {
		return panel.Render(line)
	}
	return panel.Bold(true).Foreground(mint).Render(fit(line[:i], 10)) + panel.Render(strings.TrimSpace(line[i:]))
}

func (m *model) scrollHelp(delta int) {
	m.helpTop = max(0, min(m.helpTop+delta, len(shortcuts)-max(1, m.height-2)))
}

func (m *model) helpView() string {
	if m.width >= 36 && m.height >= len(shortcuts)+8 {
		lines := []string{badge.Render("Shortcuts"), ""}
		for _, line := range shortcuts {
			lines = append(lines, helpLine(line))
		}
		box := card.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box, lipgloss.WithWhitespaceBackground(ink))
	}
	var out []string
	if m.height > 1 {
		out = append(out, fill(badge.Render("Shortcuts"), m.width, barStyle))
	}
	for y := 0; y < m.height-2; y++ {
		line := ""
		if i := y + m.helpTop; i < len(shortcuts) {
			line = helpLine(shortcuts[i])
		}
		out = append(out, fill(panel.Render(" ")+line, m.width, panel))
	}
	out = append(out, fill(barStyle.Render(" esc close  ↑↓ scroll"), m.width, barStyle))
	return strings.Join(out, "\n")
}
