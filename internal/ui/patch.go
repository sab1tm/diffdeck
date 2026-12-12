package ui

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"diffdeck/internal/worktree"
)

type patchLine struct {
	gutter, body string
	kind         byte
	width        int
}

type syntax struct {
	before, after [][]chroma.Token
}

func tokenize(ctx context.Context, lexer chroma.Lexer, data []byte) (lines [][]chroma.Token) {
	if len(data) == 0 || bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) || ctx.Err() != nil {
		return nil
	}
	defer func() {
		if recover() != nil {
			lines = nil
		}
	}()
	next, err := lexer.Tokenise(nil, string(data))
	if err != nil {
		return nil
	}
	var tokens []chroma.Token
	for ctx.Err() == nil {
		token := next()
		if token == chroma.EOF {
			return chroma.SplitTokensIntoLines(tokens)
		}
		tokens = append(tokens, token)
	}
	return nil
}

func (m *model) syntax(ctx context.Context, item row, patch worktree.Patch) syntax {
	if patch.Truncated || !strings.Contains(patch.Text, "\n@@ ") {
		return syntax{}
	}
	lexer := lexers.Match(item.file.Path)
	if lexer == nil {
		return syntax{}
	}
	before, after := m.git.Sources(ctx, *item.repo, item.file)
	return syntax{tokenize(ctx, lexer, before), tokenize(ctx, lexer, after)}
}

func background(kind byte) lipgloss.Style {
	style := lipgloss.NewStyle()
	switch kind {
	case '+':
		return style.Background(lipgloss.AdaptiveColor{Light: "#dcfce7", Dark: "#143527"})
	case '-':
		return style.Background(lipgloss.AdaptiveColor{Light: "#ffe4e6", Dark: "#42232b"})
	}
	return style
}

func tokenStyle(base lipgloss.Style, t chroma.TokenType) lipgloss.Style {
	switch {
	case t.InCategory(chroma.Keyword):
		return base.Foreground(lipgloss.AdaptiveColor{Light: "#7c3aed", Dark: "#c4a7ff"})
	case t.InCategory(chroma.Comment):
		return base.Italic(true).Foreground(lipgloss.AdaptiveColor{Light: "#526271", Dark: "#97aab8"})
	case t.InSubCategory(chroma.LiteralString):
		return base.Foreground(lipgloss.AdaptiveColor{Light: "#916000", Dark: "#f5ce89"})
	case t.InSubCategory(chroma.LiteralNumber):
		return base.Foreground(lipgloss.AdaptiveColor{Light: "#a43c00", Dark: "#ffab80"})
	case t == chroma.NameClass || t == chroma.NameBuiltin || t == chroma.NameDecorator:
		return base.Foreground(lipgloss.AdaptiveColor{Light: "#006e76", Dark: "#71d7d3"})
	case t == chroma.NameFunction:
		return base.Foreground(lipgloss.AdaptiveColor{Light: "#215ab3", Dark: "#85baff"})
	}
	return base
}

func renderCode(base lipgloss.Style, text string, lines [][]chroma.Token, number int) string {
	if number <= 0 || number > len(lines) {
		return base.Render(text)
	}
	var rendered, plain strings.Builder
	for _, token := range lines[number-1] {
		part := clean(strings.TrimRight(token.Value, "\r\n"))
		plain.WriteString(part)
		rendered.WriteString(tokenStyle(base, token.Type).Render(part))
	}
	if plain.String() != text {
		return base.Render(text)
	}
	return rendered.String()
}

func formatPatch(ctx context.Context, text string, source syntax) []patchLine {
	var lines []patchLine
	oldLine, newLine := 0, 0
	inHunk := false
	for raw := range strings.SplitSeq(strings.TrimSuffix(text, "\n"), "\n") {
		if ctx.Err() != nil {
			return nil
		}
		line := clean(strings.TrimSuffix(raw, "\r"))
		if strings.HasPrefix(line, "diff --git ") {
			inHunk = false
			continue
		}
		if match := hunk.FindStringSubmatch(line); match != nil {
			oldLine, _ = strconv.Atoi(match[1])
			newLine, _ = strconv.Atoi(match[3])
			inHunk = true
			lines = append(lines, patchLine{body: accent.Render(line), width: ansi.StringWidth(line)})
			continue
		}
		if !inHunk && (strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ")) {
			continue
		}
		if !inHunk || len(line) == 0 || !strings.ContainsRune("+- ", rune(line[0])) {
			lines = append(lines, patchLine{body: line, width: ansi.StringWidth(line)})
			continue
		}
		kind := line[0]
		base := background(kind)
		gutter := base
		number, tokens := newLine, source.after
		switch kind {
		case '-':
			gutter = base.Foreground(lipgloss.Color("1")).Bold(true)
			number, tokens = oldLine, source.before
			oldLine++
		case '+':
			gutter = base.Foreground(lipgloss.Color("2")).Bold(true)
			newLine++
		default:
			oldLine++
			newLine++
		}
		lines = append(lines, patchLine{
			gutter: gutter.Render(fmt.Sprintf("%4d %c ", number, kind)),
			body:   renderCode(base, line[1:], tokens, number),
			kind:   kind, width: ansi.StringWidth(line[1:]),
		})
	}
	return lines
}

func (line patchLine) render(width, offset int) string {
	space := width - ansi.StringWidth(line.gutter)
	if space <= 0 {
		return fit(line.gutter, width)
	}
	body := line.body
	if offset > 0 {
		body = ansi.TruncateLeft(body, offset, "")
	}
	if line.width-offset > space {
		body = ansi.Truncate(body, space, "…")
	}
	padding := strings.Repeat(" ", max(0, space-ansi.StringWidth(body)))
	return line.gutter + body + background(line.kind).Render(padding)
}
