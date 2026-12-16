package ui

import (
	"context"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diffdeck/internal/worktree"
)

func TestTreeKeepsSelectionAcrossFilteringAndFolding(t *testing.T) {
	m := New(context.Background(), ".", nil, nil)
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "project"}, Changes: []worktree.Change{
		{Path: ".idea/project.xml", Kind: 'A'},
		{Path: "src/main/java/._a.java", Kind: 'A'},
		{Path: "src/main/java/a.java", Kind: 'M', Counts: worktree.Counts{Added: 2, Deleted: 1}},
		{Path: "src/main/java/b.java", Kind: 'D'},
	}}
	m.data = worktree.Update{Repos: []*worktree.Snapshot{repo}}
	m.rebuild(row{})
	selected := m.selected()
	if len(m.rows) != 4 || m.rows[1].dir != "src/main/java" || selected.file.Path != "src/main/java/a.java" || m.totals.Added != 2 || m.rows[0].count != 2 {
		t.Fatalf("%+v", m.rows)
	}
	m.filter = false
	m.rebuild(selected)
	if m.selected().key() != selected.key() || m.rows[0].count != 4 {
		t.Fatal("selection lost on filter toggle")
	}
	m.toggle(true)
	if m.selected().dir != "src/main/java" || len(m.rows) != 4 {
		t.Fatal("folder did not collapse")
	}
	m.toggle(false)
	if len(m.rows) != 7 {
		t.Fatal("folder did not expand")
	}
}

func TestTreeAndDiffNavigation(t *testing.T) {
	m := New(context.Background(), ".", nil, nil)
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 6})
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "project"}, Changes: []worktree.Change{{Path: "one.go", Kind: 'A'}, {Path: "two.go", Kind: 'M'}}}
	m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo}})
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyDown}); cmd != nil || m.request != 0 || strings.Contains(m.View(), "│") {
		t.Fatal("tree loaded a patch")
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter}); cmd == nil || !m.showDiff {
		t.Fatal("missing diff request")
	}
	id := m.request
	m.Update(result{id: id, lines: []patchLine{{body: "patch text"}}})
	if view := m.View(); !strings.Contains(view, "patch text") || strings.Contains(view, "one.go") {
		t.Fatal(view)
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(result{id: id, lines: []patchLine{{body: "late patch"}}})
	if m.showDiff || m.selected().file.Path != "two.go" || len(m.patch.lines) != 0 || !strings.Contains(m.View(), "one.go") {
		t.Fatal(m.View())
	}
}

func TestTreeLabelsAndLineCounts(t *testing.T) {
	m := New(context.Background(), ".", nil, nil)
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "project"}, Branch: "dev", Changes: []worktree.Change{
		{Path: "src/example.go", Kind: 'M', Counts: worktree.Counts{Added: 123, Deleted: 12}},
		{Path: "src/new.go", Kind: 'A', Counts: worktree.Counts{Added: 2}},
	}}
	m.data = worktree.Update{Repos: []*worktree.Snapshot{repo}}
	m.rebuild(row{})
	for i, want := range []string{m.icons.repo + " project", m.icons.open + " src", "example.go", "new.go"} {
		line := ansi.Strip(m.treeLine(i, 48))
		if !strings.Contains(line, want) || ansi.StringWidth(line) != 48 || strings.Contains(line, "M example.go") || strings.Contains(line, "A new.go") {
			t.Fatal(line)
		}
	}
	if !strings.Contains(ansi.Strip(m.treeLine(0, 48)), m.branchIcon()+" dev") {
		t.Fatal("missing branch")
	}
	if got := strings.Fields(ansi.Strip(m.treeLine(2, 32))); strings.Join(got[len(got)-2:], " ") != "+123 -12" {
		t.Fatal(got)
	}
}

func TestTreeHeaderShowsSelectedPath(t *testing.T) {
	m := New(context.Background(), "/workspace", nil, nil)
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "/workspace/service"}, Branch: "dev", Changes: []worktree.Change{{Path: "src/main.go", Kind: 'M'}}}
	m.data = worktree.Update{Repos: []*worktree.Snapshot{repo}}
	m.rebuild(row{})
	m.width = 80
	header := ansi.Strip(m.treeHeader(m.selected(), true))
	if !strings.Contains(header, "service/src/main.go") {
		t.Fatal(header)
	}
	if got := ansi.Strip(m.treeLine(0, 80)); !strings.Contains(got, "service") || strings.Contains(got, "workspace/service") {
		t.Fatal(got)
	}
}

func TestCompactPathKeepsBothEnds(t *testing.T) {
	full := "network-dev-common/src/main/java/kz/telecom/networkdev/common"
	got := compactPath(full, 46)
	if !strings.HasPrefix(got, "network-dev-common/") || !strings.HasSuffix(got, "/common") || !strings.Contains(got, "…") || ansi.StringWidth(got) > 46 {
		t.Fatal(got)
	}
	if got := compactPath(full, 80); got != full {
		t.Fatal(got)
	}
}

func TestPinnedRepositoryAndActivity(t *testing.T) {
	m := New(context.Background(), ".", nil, nil)
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 5})
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "project"}, Changes: []worktree.Change{
		{Path: "src/a", Counts: worktree.Counts{Added: 5}},
		{Path: "src/b"}, {Path: "src/c"},
	}}
	m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo}, Touched: map[string]bool{filepath.Join("project", "src", "c"): true}})
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	view := ansi.Strip(m.View())
	if !strings.Contains(view, "project/src/c") || !strings.Contains(view, "3 files") || strings.Contains(view, "-0") || !m.isRecent(m.selected()) {
		t.Fatal(view)
	}
	m.Update(flashExpired(time.Now().Add(2 * time.Second)))
	if m.isRecent(m.selected()) {
		t.Fatal("stale highlight")
	}
}

func TestEmptyTreeDistinguishesFilteredChanges(t *testing.T) {
	m := New(context.Background(), ".", nil, nil)
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 10})
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "project"}}
	m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo}})
	if !strings.Contains(m.View(), "Working tree clean") {
		t.Fatal(m.View())
	}
	repo.Changes = []worktree.Change{{Path: ".idea/test"}}
	m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo}})
	if !strings.Contains(m.View(), "1 hidden") || strings.Contains(m.View(), "Working tree clean") {
		t.Fatal(m.View())
	}
}

func TestTreeClickAndIndentation(t *testing.T) {
	m := New(context.Background(), ".", nil, nil)
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 6})
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "project"}, Changes: []worktree.Change{
		{Path: "src/a.go"}, {Path: "src/b.go"}, {Path: "test/a.go"},
	}}
	m.Update(worktree.Update{Repos: []*worktree.Snapshot{repo}})
	if strings.ContainsAny(m.View(), "│├└") || !strings.HasPrefix(ansi.Strip(m.treeLine(3, 48)), "    ") {
		t.Fatal(m.View())
	}
	click := func(y int) {
		m.Update(tea.MouseMsg{X: 4, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionPress})
	}
	release := func(y int) {
		m.Update(tea.MouseMsg{X: 4, Y: y, Button: tea.MouseButtonLeft, Action: tea.MouseActionRelease})
	}
	click(2)
	release(2)
	if len(m.rows) != 6 || m.selected().dir != "src" || m.collapsed[m.selected().key()] {
		t.Fatal("single click changed folder", m.View())
	}
	click(2)
	release(2)
	if len(m.rows) != 4 || !m.collapsed[m.selected().key()] {
		t.Fatal("double click did not collapse folder", m.View())
	}
	click(2)
	release(2)
	click(2)
	release(2)
	if len(m.rows) != 6 || m.collapsed[m.selected().key()] {
		t.Fatal("double click did not expand folder", m.View())
	}
	click(4)
	release(4)
	if m.showDiff || m.selected().file.Path != "src/b.go" {
		t.Fatal("single click must select the file")
	}
	click(3)
	release(3)
	if m.showDiff {
		t.Fatal("clicks on different files opened the diff")
	}
	m.clickedAt = m.clickedAt.Add(-time.Second)
	click(3)
	release(3)
	if m.showDiff {
		t.Fatal("slow clicks opened the diff")
	}
	click(3)
	release(3)
	if !m.showDiff || m.selected().file.Path != "src/a.go" {
		t.Fatal(m.View())
	}
	m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m.Update(tea.KeyMsg{Type: tea.KeyPgDown})
	click(1)
	release(1)
	click(1)
	release(1)
	if len(m.rows) != 1 || m.selected().parent != -1 {
		t.Fatal(m.View())
	}
}

func TestTreeHeaderEscapesControlCharacters(t *testing.T) {
	m := New(context.Background(), "/workspace", nil, nil)
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "/workspace/service"}, Changes: []worktree.Change{{Path: "evil\x1b[2Jname", Kind: 'A'}}}
	m.data = worktree.Update{Repos: []*worktree.Snapshot{repo}}
	m.rebuild(row{})
	m.width = 80
	if header := m.treeHeader(m.selected(), true); strings.Contains(header, "\x1b[2J") {
		t.Fatalf("%q", header)
	}
}
