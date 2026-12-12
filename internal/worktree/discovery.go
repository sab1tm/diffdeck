package worktree

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type Repository struct {
	Root      string
	GitDir    string
	CommonDir string
	Err       error
}

type Discovery struct {
	Dirs         []string
	Repositories []Repository
	Failures     []string
}

func (g *Git) Discover(ctx context.Context, start string) Discovery {
	var result Discovery
	filepath.WalkDir(start, func(path string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			result.Failures = append(result.Failures, path)
			return nil
		}
		if entry.Name() == ".git" {
			if entry.IsDir() || entry.Type().IsRegular() {
				result.Repositories = append(result.Repositories, g.Resolve(ctx, filepath.Dir(path)))
			}
			if entry.IsDir() {
				return filepath.SkipDir
			}
		}
		if entry.IsDir() {
			result.Dirs = append(result.Dirs, path)
		}
		return nil
	})
	return result
}

func (g *Git) Resolve(ctx context.Context, dir string) Repository {
	repo := Repository{Root: dir}
	if _, err := os.Lstat(filepath.Join(dir, ".git")); err != nil {
		repo.Err = err
		return repo
	}
	out, err := g.output(ctx, dir, "rev-parse", "--path-format=absolute", "--show-toplevel", "--absolute-git-dir", "--git-common-dir")
	if err != nil {
		repo.Err = err
		return repo
	}
	paths := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(paths) != 3 {
		repo.Err = fmt.Errorf("unexpected rev-parse output: %q", out)
		return repo
	}
	repo.Root, repo.GitDir, repo.CommonDir = filepath.Clean(paths[0]), filepath.Clean(paths[1]), filepath.Clean(paths[2])
	if !filepath.IsAbs(repo.Root) || !filepath.IsAbs(repo.GitDir) || !filepath.IsAbs(repo.CommonDir) {
		repo.Err = fmt.Errorf("Git returned a relative repository path")
	}
	return repo
}

func Contains(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
