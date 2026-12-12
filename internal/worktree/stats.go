package worktree

import (
	"bytes"
	"os"
)

type Counts struct {
	Added, Deleted int
	Unknown        bool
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
