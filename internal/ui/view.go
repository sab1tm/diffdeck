package ui

import (
	"fmt"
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

func formatPatch(text string) []string {
	var lines []string
	oldLine, newLine := 0, 0
	inHunk := false
	for raw := range strings.SplitSeq(strings.TrimSuffix(text, "\n"), "\n") {
		line := clean(strings.TrimSuffix(raw, "\r"))
		if strings.HasPrefix(line, "diff --git ") {
			inHunk = false
			continue
		}
		if match := hunk.FindStringSubmatch(line); match != nil {
			oldLine, _ = strconv.Atoi(match[1])
			newLine, _ = strconv.Atoi(match[3])
			inHunk = true
			lines = append(lines, accent.Render(line))
			continue
		}
		if !inHunk {
			if strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") {
				continue
			}
			lines = append(lines, line)
			continue
		}
		if len(line) == 0 {
			continue
		}
		switch line[0] {
		case '-':
			lines = append(lines, removed.Render(fmt.Sprintf("%4d %s", oldLine, line)))
			oldLine++
		case '+':
			lines = append(lines, added.Render(fmt.Sprintf("%4d %s", newLine, line)))
			newLine++
		case ' ':
			lines = append(lines, fmt.Sprintf("%4d %s", newLine, line))
			newLine++
			oldLine++
		default:
			lines = append(lines, line)
		}
	}
	return lines
}

func fit(text string, width int) string {
	if width <= 0 {
		return ""
	}
	text = ansi.Truncate(text, width, "…")
	return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
}

func (m *model) treeLine(index, width int) string {
	if index >= len(m.rows) {
		return fit("", width)
	}
	item := m.rows[index]
	var label string
	if item.file.Path == "" {
		name, _ := filepath.Rel(m.root, item.repo.Root)
		if name == "." {
			name = filepath.Base(m.root)
		}
		marker := "▾ "
		if m.collapsed[item.repo.Root] {
			marker = "▸ "
		}
		label = marker + clean(filepath.ToSlash(name))
		if item.repo.Err != nil {
			label += " !"
		} else if ansi.StringWidth(label+" "+item.repo.Branch) <= width {
			label += " " + clean(item.repo.Branch)
		}
	} else {
		path := clean(item.file.Path)
		if excess := ansi.StringWidth(path) - (width - 3); excess > 0 {
			path = ansi.TruncateLeft(path, excess+1, "…")
		}
		label = fmt.Sprintf(" %c %s", item.file.Kind, path)
	}
	label = fit(label, width)
	if index == m.cursor {
		return highlight.Render(label)
	}
	if item.file.Path == "" {
		return accent.Render(label)
	}
	return label
}

func (m *model) View() string {
	if m.height < 1 || m.width < 1 {
		return ""
	}
	left := min(36, max(12, m.width/3), m.width/2)
	if m.full {
		left = 0
	}
	current := m.selected()
	title := "No changes"
	if current.repo != nil {
		title = clean(current.file.Path)
		if title == "" {
			title = clean(filepath.Base(current.repo.Root))
		}
	}
	header := "Changes"
	if m.focusDiff {
		title = "› " + title
	} else {
		header = "› " + header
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
			line = accent.Render(title)
		case current.repo != nil && current.repo.Err != nil && y == 1:
			line = clean(current.repo.Err.Error())
		case index < len(m.patch.lines):
			line = m.patch.lines[index]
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
	if m.data.Status != "" {
		footer = clean(m.data.Status)
	}
	if m.patch.truncated {
		footer = "Diff truncated  " + footer
	}
	screen.WriteString(fit(footer, m.width))
	return screen.String()
}
