package ui

import (
	"path"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func fileIcon(name string) (string, lipgloss.Color) {
	name = strings.ToLower(name)
	switch name {
	case "dockerfile", "containerfile":
		return "\ue7b0", "#4AA7F8"
	case ".gitignore", ".gitattributes", ".gitmodules":
		return "\ue702", "#F47654"
	case "go.mod", "go.sum":
		return "\ue724", "#48CBE2"
	}
	switch path.Ext(name) {
	case ".java":
		return "\ue738", "#F49253"
	case ".kt", ".kts":
		return "\ue81b", "#B28AFF"
	case ".gradle":
		return "\ue7f2", "#54CDB9"
	case ".go":
		return "\ue724", "#48CBE2"
	case ".sql":
		return "\ue706", "#7DBAF9"
	case ".bpmn":
		return "\uebb9", "#C69BDC"
	case ".properties", ".conf", ".ini", ".toml", ".env":
		return "\ue615", "#ABB5C4"
	case ".xml":
		return "\ue8ea", "#F5A262"
	case ".yaml", ".yml":
		return "\ue8eb", "#CF8EAD"
	case ".json", ".jsonc":
		return "\ue80b", "#EACB69"
	case ".md", ".mdx":
		return "\ue609", "#92B9F7"
	case ".py":
		return "\ue73c", "#FFD866"
	case ".js", ".mjs", ".cjs":
		return "\ue781", "#F7DF69"
	case ".ts":
		return "\ue8ca", "#60A5FA"
	case ".tsx", ".jsx":
		return "\ue7ba", "#61DAFB"
	case ".html", ".htm":
		return "\ue736", "#F07754"
	case ".css", ".scss":
		return "\ue749", "#A38CF4"
	case ".sh", ".bash", ".zsh":
		return "\ue760", "#85C982"
	case ".rs":
		return "\ue7a8", "#E99676"
	case ".png", ".jpg", ".jpeg", ".svg", ".gif", ".webp":
		return "\ueaea", "#C997DB"
	case ".pdf":
		return "\ueaeb", "#FA8383"
	case ".zip", ".gz", ".tar":
		return "\ueaef", "#E5BC77"
	default:
		return "\uea7b", "#939CAA"
	}
}
