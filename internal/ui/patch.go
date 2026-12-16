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

func renderCode(kind byte, text string, lines [][]chroma.Token, number int, changes []word) string {
	base := background(kind)
	color := lipgloss.Color("#24553B")
	if kind == '-' {
		color = "#713139"
	}
	rendered := codeRenderer{changes: changes, color: color}
	if number <= 0 || number > len(lines) {
		rendered.write(base, text)
		return rendered.String()
	}
	var plain strings.Builder
	for _, token := range lines[number-1] {
		part := clean(strings.TrimRight(token.Value, "\r\n"))
		if part == "" {
			continue
		}
		if token.Type == chroma.Name && part[0] >= '0' && part[0] <= '9' {
			if _, err := strconv.ParseFloat(part, 64); err == nil {
				token.Type = chroma.LiteralNumber
			}
		}
		plain.WriteString(part)
		rendered.write(tokenStyle(base, token.Type), part)
	}
	if plain.String() != text {
		fallback := codeRenderer{changes: changes, color: color}
		fallback.write(base, text)
		return fallback.String()
	}
	return rendered.String()
}

func formatPatch(ctx context.Context, text string, source syntax) []patchLine {
	var lines []patchLine
	oldLine, newLine := 0, 0
	oldMode := ""
	inHunk := false
	rawLines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for i, raw := range rawLines {
		rawLines[i] = clean(strings.TrimSuffix(raw, "\r"))
	}
	changes := wordChanges(ctx, rawLines)
	for index, line := range rawLines {
		if ctx.Err() != nil {
			return nil
		}

		if strings.HasPrefix(line, "diff --git ") {
			inHunk = false
			continue
		}
		if match := hunk.FindStringSubmatch(line); match != nil {
			oldLine, _ = strconv.Atoi(match[1])
			newLine, _ = strconv.Atoi(match[3])
			inHunk = true
			if oldLine > 1 || newLine > 1 {
				lines = append(lines, patchLine{kind: '@', body: hunkStyle.Render(line), width: ansi.StringWidth(line)})
			}
			continue
		}
		if !inHunk && (strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") ||
			strings.HasPrefix(line, "new file mode ") || strings.HasPrefix(line, "deleted file mode ")) {
			continue
		}
		if !inHunk {
			if mode, ok := strings.CutPrefix(line, "old mode "); ok {
				oldMode = mode
				continue
			}
			if mode, ok := strings.CutPrefix(line, "new mode "); ok {
				line = modeNote(oldMode, mode)
			}
			line = binaryNote(line)
		}
		if !inHunk || len(line) == 0 || !strings.ContainsRune("+- ", rune(line[0])) {
			lines = append(lines, patchLine{body: editor.Render(line), width: ansi.StringWidth(line)})
			continue
		}
		kind := line[0]
		base := background(kind)
		gutter := base.Foreground(lipgloss.Color("#92969B"))
		number, tokens := newLine, source.after
		switch kind {
		case '-':
			gutter = base.Foreground(coral).Bold(true)
			number, tokens = oldLine, source.before
			oldLine++
		case '+':
			gutter = base.Foreground(mint).Bold(true)
			newLine++
		default:
			oldLine++
			newLine++
		}
		lines = append(lines, patchLine{
			gutter: gutter.Render(fmt.Sprintf("%4d %c ", number, kind)),
			body:   renderCode(kind, line[1:], tokens, number, changes[index]),
			kind:   kind, width: ansi.StringWidth(line[1:]),
		})
	}
	return lines
}

// modeNote summarizes Git's "old mode" and "new mode" lines.
func modeNote(old, new string) string {
	note := "File mode " + old + " → " + new
	switch {
	case new == "100755":
		note += " (executable)"
	case old == "100755":
		note += " (not executable)"
	}
	return note
}

// binaryNote replaces Git's "Binary files a and b differ" line with a short summary.
func binaryNote(line string) string {
	if !strings.HasPrefix(line, "Binary files ") || !strings.HasSuffix(line, " differ") {
		return line
	}
	switch {
	case strings.HasPrefix(line, "Binary files /dev/null and "):
		return "Binary file added"
	case strings.HasSuffix(line, " and /dev/null differ"):
		return "Binary file deleted"
	}
	return "Binary file changed"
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
