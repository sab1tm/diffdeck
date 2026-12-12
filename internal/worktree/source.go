package worktree

import (
	"context"
	"io"
	"os"
	"path/filepath"
)

func readSource(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(data)) > limit {
		return nil, errOutputLimit
	}
	return data, err
}

func (g *Git) Sources(ctx context.Context, snapshot Snapshot, file Change) (before, after []byte) {
	const limit = 256 << 10
	if file.Kind != 'D' {
		path := filepath.Join(snapshot.Root, filepath.FromSlash(file.Path))
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() && info.Size() <= limit {
			after, _ = readSource(path, limit)
		}
	}
	if file.Kind != 'A' {
		data, _, err := g.run(ctx, snapshot.Root, limit+1, nil, "cat-file", "blob", snapshot.Base+":"+file.Path)
		if err == nil {
			before = data
		}
	}
	return before, after
}
