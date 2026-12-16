package ui

import (
	"github.com/alecthomas/chroma/v2"
	"github.com/charmbracelet/lipgloss"
)

const (
	ink      = lipgloss.Color("#0E1117")
	blue     = lipgloss.Color("#6CA6F9")
	mint     = lipgloss.Color("#74DFBE")
	coral    = lipgloss.Color("#FF8E9D")
	lilac    = lipgloss.Color("#B7A4FF")
	slate    = lipgloss.Color("#94A3BD")
	muted    = lipgloss.Color("#707D91")
	addCount = lipgloss.Color("#79A789")
	delCount = lipgloss.Color("#CB858B")
)

var (
	editor      = lipgloss.NewStyle().Background(ink).Foreground(lipgloss.Color("#BCBEC4"))
	panel       = editor
	heading     = panel.Foreground(lipgloss.Color("#DFE1E5")).Bold(true)
	repository  = editor.Background(lipgloss.Color("#151C29")).Foreground(lipgloss.Color("#DFE1E5")).Bold(true)
	folderStyle = panel.Foreground(lipgloss.Color("#B4BDD0"))
	branchBar   = panel.Background(lipgloss.Color("#151C29")).Foreground(lilac)
	statusStyle = panel.Background(lipgloss.Color("#171E28")).Foreground(slate)
	barStyle    = panel.Background(lipgloss.Color("#1B2333")).Foreground(slate)
	badge       = lipgloss.NewStyle().Bold(true).Foreground(ink).Background(mint).Padding(0, 1)
	card        = panel.Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#394960")).BorderBackground(ink).Padding(1, 2)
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
