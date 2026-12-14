package ui

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/lipgloss"
)

const (
	green       = lipgloss.Color("#6AAB73")
	red         = lipgloss.Color("#F07878")
	blue        = lipgloss.Color("#6CA6F9")
	branchColor = lipgloss.Color("#AD91C4")
	muted       = lipgloss.Color("#707D91")
	addCount    = lipgloss.Color("#79A789")
	delCount    = lipgloss.Color("#CB858B")
)

var (
	editor      = lipgloss.NewStyle().Background(lipgloss.Color("#0E1117")).Foreground(lipgloss.Color("#BCBEC4"))
	panel       = editor
	heading     = panel.Foreground(lipgloss.Color("#DFE1E5")).Bold(true)
	repository  = editor.Background(lipgloss.Color("#191F29")).Foreground(lipgloss.Color("#DFE1E5")).Bold(true)
	folderStyle = panel.Foreground(lipgloss.Color("#9AA6B6"))
	selection   = lipgloss.Color("#202F42")
	statusStyle = panel.Background(lipgloss.Color("#171E28")).Foreground(lipgloss.Color("#ABB6C6"))
	hunkStyle   = editor.Background(lipgloss.Color("#172231")).Foreground(lipgloss.Color("#93AFD4"))
)

func background(kind byte) lipgloss.Style {
	switch kind {
	case '+':
		return editor.Background(lipgloss.Color("#152D24"))
	case '-':
		return editor.Background(lipgloss.Color("#321E25"))
	case '@':
		return hunkStyle
	}
	return editor
}

func tokenStyle(base lipgloss.Style, t chroma.TokenType) lipgloss.Style {
	switch {
	case t.InCategory(chroma.Keyword):
		return base.Foreground(lipgloss.Color("#CF8E6D"))
	case t.InCategory(chroma.Comment):
		return base.Foreground(lipgloss.Color("#858B94"))
	case t.InSubCategory(chroma.LiteralString):
		return base.Foreground(lipgloss.Color("#6AAB73"))
	case t.InSubCategory(chroma.LiteralNumber):
		return base.Foreground(lipgloss.Color("#2AACB8"))
	case t == chroma.NameDecorator:
		return base.Foreground(lipgloss.Color("#B3AE60"))
	case t == chroma.NameFunction:
		return base.Foreground(lipgloss.Color("#56A8F5"))
	case t == chroma.NameConstant:
		return base.Italic(true).Foreground(lipgloss.Color("#C77DBB"))
	case t == chroma.NameVariableInstance || t == chroma.NameAttribute:
		return base.Foreground(lipgloss.Color("#C77DBB"))
	}
	return base
}
