package worktree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Change struct {
	Counts
	Path      string
	Kind      byte
	Untracked bool
	headIndex bool
}

type Snapshot struct {
	Repository
	Base    string
	Branch  string
	Changes []Change
}

type Patch struct {
	Text      string
	Truncated bool
}

var diffOptions = []string{
	"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames",
	"--ignore-submodules=dirty", "--submodule=short", "--no-relative",
}

func (g *Git) Snapshot(ctx context.Context, repo Repository, roots []string) Snapshot {
	snapshot := Snapshot{Repository: repo}
	if repo.Err != nil {
		return snapshot
	}
	head, code, err := g.run(ctx, repo.Root, 4096, nil, "rev-parse", "--verify", "--quiet", "HEAD")
	if err != nil && code != 1 {
		snapshot.Err = err
		return snapshot
	}
	snapshot.Base = strings.TrimSpace(string(head))
	if snapshot.Base == "" {
		base, err := g.output(ctx, repo.Root, "hash-object", "-t", "tree", "--stdin")
		if err != nil {
			snapshot.Err = err
			return snapshot
		}
		snapshot.Base = strings.TrimSpace(base)
	}
	branch, _, _ := g.run(ctx, repo.Root, 4096, nil, "symbolic-ref", "--quiet", "--short", "HEAD")
	snapshot.Branch = strings.TrimSuffix(string(branch), "\n")
	if snapshot.Branch == "" {
		snapshot.Branch = "detached"
	}
	args := append(slices.Clone(diffOptions), "--name-status", "-z", snapshot.Base, "--")
	tracked, err := g.output(ctx, repo.Root, args...)
	if err != nil {
		snapshot.Err = err
		return snapshot
	}
	untracked, err := g.output(ctx, repo.Root, "ls-files", "--others", "--exclude-standard", "-z", "--")
	if err != nil {
		snapshot.Err = err
		return snapshot
	}
	changes := parseChanges(tracked)
	recreated := make(map[string]bool)
	for path, change := range changes {
		if nestedPath(repo.Root, path, roots, true) {
			delete(changes, path)
			continue
		}
		if change.Kind == 'D' {
			if _, err := os.Lstat(filepath.Join(repo.Root, filepath.FromSlash(path))); err == nil {
				recreated[path] = true
			}
		}
	}
	var index string
	if len(recreated) > 0 {
		var cleanup func()
		index, cleanup, err = g.headIndex(ctx, snapshot)
		if err != nil {
			snapshot.Err = err
			return snapshot
		}
		defer cleanup()
		out, _, err := g.runWithIndex(ctx, repo.Root, index, 16*1024*1024, nil, args...)
		if err != nil {
			snapshot.Err = err
			return snapshot
		}
		actual := parseChanges(string(out))
		for path := range recreated {
			if change, ok := actual[path]; ok {
				change.headIndex = true
				changes[path] = change
			} else {
				delete(changes, path)
			}
		}
	}
	for _, path := range strings.Split(untracked, "\x00") {
		if path == "" || strings.HasSuffix(path, "/") || nestedPath(repo.Root, path, roots, false) || recreated[path] {
			continue
		}
		changes[path] = Change{Path: path, Kind: 'A', Untracked: true}
	}
	for _, change := range changes {
		snapshot.Changes = append(snapshot.Changes, change)
	}
	slices.SortFunc(snapshot.Changes, func(a, b Change) int { return strings.Compare(a.Path, b.Path) })
	g.populateCounts(ctx, &snapshot, index)
	return snapshot
}

func parseChanges(list string) map[string]Change {
	result := make(map[string]Change)
	fields := strings.Split(list, "\x00")
	for i := 0; i+1 < len(fields) && fields[i] != ""; i += 2 {
		path := fields[i+1]
		result[path] = Change{Path: path, Kind: fields[i][0]}
	}
	return result
}

func (g *Git) headIndex(ctx context.Context, snapshot Snapshot) (string, func(), error) {
	dir, err := os.MkdirTemp("", "diffdeck-index-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	index := filepath.Join(dir, "index")
	if _, _, err := g.runWithIndex(ctx, snapshot.Root, index, 4096, nil, "-c", "core.splitIndex=false", "read-tree", snapshot.Base); err != nil {
		cleanup()
		return "", nil, err
	}
	return index, cleanup, nil
}

func nestedPath(root, path string, roots []string, allowRoot bool) bool {
	full := filepath.Join(root, filepath.FromSlash(path))
	for _, nested := range roots {
		if nested != root && Contains(root, nested) && Contains(nested, full) && (!allowRoot || full != nested) {
			return true
		}
	}
	return false
}

func (g *Git) Diff(ctx context.Context, snapshot Snapshot, change Change) (Patch, error) {
	args := append(slices.Clone(diffOptions),
		"--src-prefix=a/", "--dst-prefix=b/",
		"--output-indicator-new=+", "--output-indicator-old=-", "--output-indicator-context= ",
	)
	index := ""
	if change.headIndex {
		var cleanup func()
		var err error
		index, cleanup, err = g.headIndex(ctx, snapshot)
		if err != nil {
			return Patch{}, err
		}
		defer cleanup()
	}
	contextArg := len(args)
	if change.Untracked {
		path := filepath.Join(snapshot.Root, filepath.FromSlash(change.Path))
		info, err := os.Lstat(path)
		if err != nil {
			return Patch{}, err
		}
		if !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 {
			return Patch{}, fmt.Errorf("unsupported file type")
		}
		if info.Mode().IsRegular() && info.Size() == 0 {
			return Patch{Text: "Empty file added"}, nil
		}
		args = append(args, "--no-index", "--", "/dev/null", change.Path)
	} else {
		args = append(args, "-U"+strconv.Itoa(MaxPatchBytes), snapshot.Base, "--", change.Path)
	}
	out, code, err := g.runWithIndex(ctx, snapshot.Root, index, MaxPatchBytes, nil, args...)
	if errors.Is(err, errOutputLimit) && !change.Untracked {
		args[contextArg] = "-U3"
		out, _, err = g.runWithIndex(ctx, snapshot.Root, index, MaxPatchBytes, nil, args...)
		if err == nil || errors.Is(err, errOutputLimit) {
			return Patch{Text: string(out), Truncated: true}, nil
		}
	}
	if errors.Is(err, errOutputLimit) {
		return Patch{Text: string(out), Truncated: true}, nil
	}
	if err != nil && !(change.Untracked && code == 1 && len(out) > 0) {
		return Patch{}, err
	}
	return Patch{Text: string(out)}, nil
}
