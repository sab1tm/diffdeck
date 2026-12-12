package worktree

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Counts struct {
	Added, Deleted int
	Unknown        bool
}

func (g *Git) counts(ctx context.Context, snapshot Snapshot, index string) map[string]Counts {
	args := append(slices.Clone(diffOptions), "--numstat", "-z", snapshot.Base, "--")
	data, _, err := g.runWithIndex(ctx, snapshot.Root, index, 16<<20, nil, args...)
	if err != nil {
		return nil
	}
	result := make(map[string]Counts)
	for record := range strings.SplitSeq(string(data), "\x00") {
		fields := strings.SplitN(record, "\t", 3)
		if len(fields) != 3 {
			continue
		}
		added, _ := strconv.Atoi(fields[0])
		deleted, _ := strconv.Atoi(fields[1])
		result[fields[2]] = Counts{Added: added, Deleted: deleted}
	}
	return result
}

func newFileCounts(path string, budget *int64) Counts {
	unknown := Counts{Unknown: true}
	if *budget <= 0 {
		return unknown
	}
	info, err := os.Lstat(path)
	if err != nil {
		return unknown
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return Counts{Added: 1}
	}
	if !info.Mode().IsRegular() || info.Size() > *budget {
		return unknown
	}
	data, err := readSource(path, *budget)
	if err != nil {
		return unknown
	}
	*budget -= int64(len(data))
	if len(data) == 0 || bytes.IndexByte(data[:min(8000, len(data))], 0) >= 0 {
		return Counts{}
	}
	lines := bytes.Count(data, []byte{'\n'})
	if data[len(data)-1] != '\n' {
		lines++
	}
	return Counts{Added: lines}
}

func (g *Git) populateCounts(ctx context.Context, snapshot *Snapshot, index string) {
	var tracked, recreated map[string]Counts
	budget := int64(8 << 20)
	for i := range snapshot.Changes {
		if ctx.Err() != nil {
			return
		}
		file := &snapshot.Changes[i]
		if file.Untracked {
			file.Counts = newFileCounts(filepath.Join(snapshot.Root, filepath.FromSlash(file.Path)), &budget)
			continue
		}
		stats := &tracked
		source := ""
		if file.headIndex {
			stats = &recreated
			source = index
		}
		if *stats == nil {
			*stats = g.counts(ctx, *snapshot, source)
			if *stats == nil {
				*stats = map[string]Counts{}
			}
		}
		count, ok := (*stats)[file.Path]
		count.Unknown = !ok
		file.Counts = count
	}
}
