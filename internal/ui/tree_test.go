package ui

import (
	"context"
	"testing"

	"diffdeck/internal/worktree"
)

func TestTreeKeepsSelectionAcrossFilteringAndFolding(t *testing.T) {
	m := New(context.Background(), ".", nil, nil).(*model)
	repo := &worktree.Snapshot{Repository: worktree.Repository{Root: "project"}, Changes: []worktree.Change{
		{Path: ".idea/project.xml", Kind: 'A'},
		{Path: "src/main/java/a.java", Kind: 'M', Counts: worktree.Counts{Added: 2, Deleted: 1}},
		{Path: "src/main/java/b.java", Kind: 'D'},
	}}
	m.data = worktree.Update{Repos: []*worktree.Snapshot{repo}}
	m.rebuild(row{})
	selected := m.selected()
	if len(m.rows) != 4 || m.rows[1].dir != "src/main/java" || selected.file.Path != "src/main/java/a.java" || m.rows[0].totals.Added != 2 || m.rows[0].count != 2 {
		t.Fatalf("%+v", m.rows)
	}
	m.filter = false
	m.rebuild(selected)
	if m.selected().key() != selected.key() || m.rows[0].count != 3 {
		t.Fatal("selection lost on filter toggle")
	}
	m.toggle(true)
	if m.selected().dir != "src/main/java" || len(m.rows) != 4 {
		t.Fatal("folder did not collapse")
	}
	m.toggle(false)
	if len(m.rows) != 6 {
		t.Fatal("folder did not expand")
	}
}
