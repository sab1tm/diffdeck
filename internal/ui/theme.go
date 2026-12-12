package ui

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/lipgloss"
)

const (
	green       = lipgloss.Color("#8BC57B")
	red         = lipgloss.Color("#F08080")
	blue        = lipgloss.Color("#82B4F5")
	branchColor = lipgloss.Color("#C5A6F7")
)

var (
	editor      = lipgloss.NewStyle().Background(lipgloss.Color("#2B2B2B")).Foreground(lipgloss.Color("#BCBEC4"))
	panel       = editor.Background(lipgloss.Color("#3C3F41"))
	heading     = panel.Foreground(lipgloss.Color("#DFE1E5")).Bold(true)
	repository  = editor.Background(lipgloss.Color("#343941")).Foreground(lipgloss.Color("#F0F1F3")).Bold(true)
	folderStyle = editor.Foreground(blue)
	highlight   = editor.Background(lipgloss.Color("#365880")).Foreground(lipgloss.Color("#FFFFFF"))
	hunkStyle   = editor.Background(lipgloss.Color("#323D48")).Foreground(lipgloss.Color("#A5C4E5"))
)

func background(kind byte) lipgloss.Style {
	switch kind {
	case '+':
		return editor.Background(lipgloss.Color("#294436"))
	case '-':
		return editor.Background(lipgloss.Color("#503538"))
	case '@':
		return hunkStyle
	}
	return editor
}

func tokenStyle(base lipgloss.Style, t chroma.TokenType) lipgloss.Style {
	switch {
	case t.InCategory(chroma.Keyword):
		return base.Foreground(lipgloss.Color("#E39452"))
	case t.InCategory(chroma.Comment):
		return base.Italic(true).Foreground(lipgloss.Color("#A0A3A5"))
	case t.InSubCategory(chroma.LiteralString):
		return base.Foreground(lipgloss.Color("#92B871"))
	case t.InSubCategory(chroma.LiteralNumber):
		return base.Foreground(lipgloss.Color("#78ACD9"))
	case t == chroma.NameDecorator:
		return base.Foreground(lipgloss.Color("#C6B647"))
	case t == chroma.NameFunction:
		return base.Foreground(lipgloss.Color("#FFC66D"))
	case t == chroma.NameConstant || t == chroma.NameVariableInstance || t == chroma.NameAttribute:
		return base.Foreground(lipgloss.Color("#C687C6"))
	}
	return base
}
