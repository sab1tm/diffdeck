package worktree

import "context"

type Update struct {
	Repos  []*Snapshot
	Status string
}

func (g *Git) Monitor(ctx context.Context, root string, updates chan<- Update) {
	found := g.Discover(ctx, root)
	var roots []string
	for _, repo := range found.Repositories {
		roots = append(roots, repo.Root)
	}
	var update Update
	for _, repo := range found.Repositories {
		s := g.Snapshot(ctx, repo, roots)
		update.Repos = append(update.Repos, &s)
	}
	select {
	case updates <- update:
	case <-ctx.Done():
	}
}
