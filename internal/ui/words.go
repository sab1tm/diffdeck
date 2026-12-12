package ui

import (
	"context"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var wordPattern = regexp.MustCompile(`[\p{L}\p{M}\p{N}_]+|[^\s]`)

type word struct {
	line, start, end int
	text             string
}

func blockWords(lines []string, start, end int) []word {
	var words []word
	for i := start; i < end; i++ {
		text := lines[i][1:]
		for _, span := range wordPattern.FindAllStringIndex(text, 1025) {
			words = append(words, word{i, span[0], span[1], text[span[0]:span[1]]})
			if len(words) > 1024 {
				return nil
			}
		}
	}
	return words
}

func wordChanges(ctx context.Context, lines []string) map[int][]word {
	changes := make(map[int][]word)
	budget := 1 << 20
	inHunk := false
	for i := 0; i < len(lines) && ctx.Err() == nil; {
		line := lines[i]
		if strings.HasPrefix(line, "diff --git ") {
			inHunk = false
		}
		if strings.HasPrefix(line, "@@ ") {
			inHunk = true
		}
		if !inHunk || !strings.HasPrefix(line, "-") {
			i++
			continue
		}
		start := i
		for i < len(lines) && strings.HasPrefix(lines[i], "-") {
			i++
		}
		split := i
		if i < len(lines) && strings.HasPrefix(lines[i], "\\ ") {
			i++
		}
		added := i
		for i < len(lines) && strings.HasPrefix(lines[i], "+") {
			i++
		}
		if added == i {
			continue
		}
		before := blockWords(lines, start, split)
		after := blockWords(lines, added, i)
		cost := (len(before) + 1) * (len(after) + 1)
		if len(before) == 0 || len(after) == 0 || cost > min(budget, 1<<17) {
			continue
		}
		budget -= cost
		compareWords(before, after, changes)
	}
	return changes
}

func compareWords(before, after []word, changes map[int][]word) {
	stride := len(after) + 1
	common := make([]int, (len(before)+1)*stride)
	for i := len(before) - 1; i >= 0; i-- {
		for j := len(after) - 1; j >= 0; j-- {
			cell := i*stride + j
			if before[i].text == after[j].text {
				common[cell] = 1 + common[cell+stride+1]
			} else {
				common[cell] = max(common[cell+1], common[cell+stride])
			}
		}
	}
	if common[0] == 0 {
		return
	}
	i, j := 0, 0
	for i < len(before) || j < len(after) {
		cell := i*stride + j
		switch {
		case i < len(before) && j < len(after) && before[i].text == after[j].text:
			i++
			j++
		case j == len(after) || i < len(before) && common[cell+stride] >= common[cell+1]:
			w := before[i]
			changes[w.line] = append(changes[w.line], w)
			i++
		default:
			w := after[j]
			changes[w.line] = append(changes[w.line], w)
			j++
		}
	}
}

type codeRenderer struct {
	strings.Builder
	offset  int
	changes []word
	color   lipgloss.Color
}

func (r *codeRenderer) write(style lipgloss.Style, text string) {
	end := r.offset + len(text)
	for len(text) > 0 && len(r.changes) > 0 && r.changes[0].start < end {
		w := r.changes[0]
		if w.start > r.offset {
			n := w.start - r.offset
			r.WriteString(style.Render(text[:n]))
			text = text[n:]
			r.offset = w.start
		}
		n := min(w.end, end) - r.offset
		r.WriteString(style.Background(r.color).Bold(true).Render(text[:n]))
		text = text[n:]
		r.offset += n
		if r.offset == w.end {
			r.changes = r.changes[1:]
		}
	}
	if text != "" {
		r.WriteString(style.Render(text))
	}
	r.offset = end
}
