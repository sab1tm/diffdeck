package ui

import (
	"fmt"
	"strconv"
	"strings"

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
		if n := len(m.patch.changes); n > 0 {
			right = fmt.Sprintf(" %d changes ", n)
			if m.active >= 0 {
				right = fmt.Sprintf(" %d / %d ", m.active+1, n)
			}
			right = barStyle.Foreground(lilac).Bold(true).Render(right)
		}
	} else {
		title = fileCount(m.files)
		if len(m.rows) > 0 && m.rows[m.treeIndex(0)].count == m.files {
			title = "Changes"
		}
		right = m.totalsBar(m.width - lipgloss.Width(tag+title) - 2)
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

// totalsBar shows the added and deleted line totals, with a proportion bar when room allows.
func (m *model) totalsBar(room int) string {
	a, d := m.totals.Added, m.totals.Deleted
	if m.totals.Unknown {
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
	n := min(18, m.width/5)
	if room-lipgloss.Width(counts)-n < 4 {
		return counts
	}
	plus := (a*n + (a+d)/2) / (a + d)
	if a > 0 && d > 0 {
		plus = max(1, min(n-1, plus))
	}
	return barStyle.Foreground(mint).Render(strings.Repeat("━", plus)) + barStyle.Foreground(coral).Render(strings.Repeat("━", n-plus)) + counts
}

func (m *model) footer() string {
	key := func(k, label string) string {
		return barStyle.Foreground(mint).Bold(true).Render(" "+k) + barStyle.Render(" "+label+" ")
	}
	left, right := "", barStyle.Foreground(lilac).Bold(true).Render(" ? ")
	if m.showDiff {
		left = key("esc", "tree")
		if m.width >= 36 {
			left += key("↑↓", "change")
		}
		if m.patch.truncated {
			left = barStyle.Foreground(coral).Render(" Diff truncated ")
		}
	} else {
		if m.hiddenCount > 0 {
			right = key("f", strconv.Itoa(m.hiddenCount)+" hidden") + right
		} else if !m.filter {
			right = key("f", "showing all") + right
		}
		if !m.chrome() {
			left = barStyle.Render(" "+fileCount(m.files)) + lineCounts(m.totals, barStyle, m.width) + barStyle.Render(" ")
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
		left = barStyle.Foreground(coral).Render(" " + clean(m.data.Status) + " ")
	}
	room := max(0, m.width-lipgloss.Width(right))
	if room == 0 {
		return fill(right, m.width, barStyle)
	}
	return fill(ansi.Truncate(left, room, "…"), room, barStyle) + right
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
