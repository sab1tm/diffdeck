package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m *model) statusBar() string {
	room := m.width - 1
	left, right := fileCount(m.files), ""
	if m.hiddenCount > 0 {
		right = fmt.Sprintf("  %d hidden  ", m.hiddenCount)
	} else if !m.filter {
		right = "  All files  "
	}
	stats := lineCounts(m.totals, statusStyle, m.width)
	if m.showDiff {
		left, right, stats = "Esc tree", "", ""
		if m.patch.truncated {
			left = "Diff truncated"
		}
	}
	if m.data.Status != "" && len(m.rows) > 0 {
		left = clean(m.data.Status) + "  " + left
	}
	if ansi.StringWidth(left+stats+right)+1 > room {
		right = ""
	}
	if ansi.StringWidth(left+stats) > room {
		stats = ""
	}
	padding := max(0, room-ansi.StringWidth(left+stats+right))
	return statusStyle.Render(fit(left, min(room, ansi.StringWidth(left)))) + stats + statusStyle.Render(strings.Repeat(" ", padding)+right) + statusStyle.Foreground(blue).Render("?")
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

func (m *model) scrollHelp(delta int) {
	m.helpTop = max(0, min(m.helpTop+delta, len(shortcuts)-max(1, m.height-2)))
}

func (m *model) helpView() string {
	var out strings.Builder
	if m.height > 1 {
		out.WriteString(heading.Render(fit("Shortcuts", m.width)) + "\n")
	}
	for y := 0; y < m.height-2; y++ {
		i := y + m.helpTop
		line, style := "", panel
		if i < len(shortcuts) {
			line = shortcuts[i]
			if line == "Tree" || line == "Diff" {
				style = heading.Foreground(blue)
			}
		}
		out.WriteString(style.Render(fit(line, m.width)) + "\n")
	}
	out.WriteString(statusStyle.Render(fit("Esc / ? close  ↑ ↓ scroll", m.width)))
	return out.String()
}
