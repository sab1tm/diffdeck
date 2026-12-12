package ui

import (
	"path"
	"strings"
)

func fileIcon(name string) string {
	name = strings.ToLower(name)
	switch name {
	case "dockerfile", "containerfile":
		return "\ue7b0"
	case ".gitignore", ".gitattributes", ".gitmodules":
		return "\ue702"
	case "go.mod", "go.sum":
		return "\ue724"
	}
	switch path.Ext(name) {
	case ".java":
		return "\ue738"
	case ".kt", ".kts":
		return "\ue81b"
	case ".gradle":
		return "\ue7f2"
	case ".go":
		return "\ue724"
	case ".sql":
		return "\ue706"
	case ".bpmn":
		return "\uebb9"
	case ".properties", ".conf", ".ini", ".toml", ".env":
		return "\ue615"
	case ".xml":
		return "\ue8ea"
	case ".yaml", ".yml":
		return "\ue8eb"
	case ".json", ".jsonc":
		return "\ue80b"
	case ".md", ".mdx":
		return "\ue609"
	case ".py":
		return "\ue73c"
	case ".js", ".mjs", ".cjs":
		return "\ue781"
	case ".ts":
		return "\ue8ca"
	case ".tsx", ".jsx":
		return "\ue7ba"
	case ".html", ".htm":
		return "\ue736"
	case ".css", ".scss":
		return "\ue749"
	case ".sh", ".bash", ".zsh":
		return "\ue760"
	case ".rs":
		return "\ue7a8"
	case ".png", ".jpg", ".jpeg", ".svg", ".gif", ".webp":
		return "\ueaea"
	case ".pdf":
		return "\ueaeb"
	case ".zip", ".gz", ".tar":
		return "\ueaef"
	default:
		return "\uea7b"
	}
}
