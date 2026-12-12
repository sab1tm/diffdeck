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
	for _, item := range []struct {
		arg  string
		dest *string
	}{
		{"--show-toplevel", &repo.Root},
		{"--absolute-git-dir", &repo.GitDir},
		{"--git-common-dir", &repo.CommonDir},
	} {
		out, err := g.output(ctx, dir, "rev-parse", "--path-format=absolute", item.arg)
		if err != nil {
			repo.Err = err
			repo.Root = dir
			return repo
		}
		*item.dest = filepath.Clean(strings.TrimSuffix(out, "\n"))
	}
	if !filepath.IsAbs(repo.Root) || !filepath.IsAbs(repo.GitDir) || !filepath.IsAbs(repo.CommonDir) {
		repo.Err = fmt.Errorf("Git returned a relative repository path")
	}
	return repo
}

func Contains(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
