package worktree

import (
	"context"
	"errors"
	"fmt"
	"maps"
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
	args := append(slices.Clone(diffOptions), "--raw", "--numstat", "-z", snapshot.Base, "--")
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
	nested := nestedRoots(repo.Root, roots)
	changes := parseChanges(tracked)
	recreated := make(map[string]bool)
	for path, change := range changes {
		if nestedPath(repo.Root, path, nested, true) {
			delete(changes, path)
			continue
		}
		if change.Kind == 'D' {
			if _, err := os.Lstat(filepath.Join(repo.Root, filepath.FromSlash(path))); err == nil {
				recreated[path] = true
			}
		}
	}
	if len(recreated) > 0 {
		index, cleanup, err := g.headIndex(ctx, snapshot)
		if err != nil {
			snapshot.Err = err
			return snapshot
		}
		out, _, err := g.runWithIndex(ctx, repo.Root, index, 16*1024*1024, nil, args...)
		cleanup()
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
	budget := int64(8 << 20)
	for _, path := range strings.Split(untracked, "\x00") {
		if path == "" || strings.HasSuffix(path, "/") || nestedPath(repo.Root, path, nested, false) || recreated[path] {
			continue
		}
		change := Change{Path: path, Kind: 'A', Untracked: true}
		change.Counts = newFileCounts(filepath.Join(repo.Root, filepath.FromSlash(path)), &budget)
		changes[path] = change
	}
	snapshot.Changes = slices.SortedFunc(maps.Values(changes), func(a, b Change) int { return strings.Compare(a.Path, b.Path) })
	return snapshot
}

// parseChanges reads `git diff --raw --numstat -z` output.
func parseChanges(list string) map[string]Change {
	result := make(map[string]Change)
	counts := make(map[string]Counts)
	fields := strings.Split(list, "\x00")
	for i := 0; i < len(fields); i++ {
		field := fields[i]
		if strings.HasPrefix(field, ":") {
			if i+1 < len(fields) {
				i++
				result[fields[i]] = Change{Path: fields[i], Kind: field[len(field)-1]}
			}
			continue
		}
		if stats := strings.SplitN(field, "\t", 3); len(stats) == 3 {
			added, _ := strconv.Atoi(stats[0])
			deleted, _ := strconv.Atoi(stats[1])
			counts[stats[2]] = Counts{Added: added, Deleted: deleted}
		}
	}
	for path, change := range result {
		count, ok := counts[path]
		count.Unknown = !ok
		change.Counts = count
		result[path] = change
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

// nestedRoots returns the repositories located inside root.
func nestedRoots(root string, roots []string) []string {
	var nested []string
	for _, other := range roots {
		if other != root && Contains(root, other) {
			nested = append(nested, other)
		}
	}
	return nested
}

func nestedPath(root, path string, nested []string, allowRoot bool) bool {
	if len(nested) == 0 {
		return false
	}
	full := filepath.Join(root, filepath.FromSlash(path))
	for _, dir := range nested {
		if Contains(dir, full) && (!allowRoot || full != dir) {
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
