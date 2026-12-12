package worktree

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const MaxPatchBytes = 512 * 1024

type Git struct {
	path  string
	slots chan struct{}
}

func NewGit() (*Git, error) {
	path, err := exec.LookPath("git")
	if err != nil {
		return nil, fmt.Errorf("find Git on PATH: %w", err)
	}
	return &Git{path: path, slots: make(chan struct{}, 3)}, nil
}

type limitedBuffer struct {
	buffer   bytes.Buffer
	limit    int
	exceeded bool
}

var errOutputLimit = errors.New("Git output exceeded the limit")

func (b *limitedBuffer) Write(data []byte) (int, error) {
	remaining := b.limit - b.buffer.Len()
	if len(data) > remaining {
		b.exceeded = true
		n, _ := b.buffer.Write(data[:remaining])
		return n, errOutputLimit
	}
	return b.buffer.Write(data)
}

func (g *Git) run(ctx context.Context, dir string, limit int, input []byte, args ...string) ([]byte, int, error) {
	return g.runWithIndex(ctx, dir, "", limit, input, args...)
}

func (g *Git) runWithIndex(ctx context.Context, dir, index string, limit int, input []byte, args ...string) ([]byte, int, error) {
	select {
	case g.slots <- struct{}{}:
		defer func() { <-g.slots }()
	case <-ctx.Done():
		return nil, -1, ctx.Err()
	}

	cmd := exec.CommandContext(ctx, g.path, append([]string{
		"--no-pager", "--no-optional-locks", "--literal-pathspecs", "-c", "core.quotePath=false",
	}, args...)...)
	cmd.Dir = dir
	for _, entry := range cmd.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY",
			"GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_PREFIX", "GIT_NAMESPACE", "GIT_OPTIONAL_LOCKS",
			"GIT_LITERAL_PATHSPECS", "GIT_GLOB_PATHSPECS", "GIT_NOGLOB_PATHSPECS", "GIT_ICASE_PATHSPECS", "LC_ALL":
			continue
		}
		cmd.Env = append(cmd.Env, entry)
	}
	cmd.Env = append(cmd.Env, "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0")
	if index != "" {
		cmd.Env = append(cmd.Env, "GIT_INDEX_FILE="+index)
	}
	cmd.Stdin = bytes.NewReader(input)
	out := limitedBuffer{limit: limit}
	stderr := limitedBuffer{limit: 8 * 1024}
	cmd.Stdout, cmd.Stderr = &out, &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, -1, ctx.Err()
	}
	if out.exceeded {
		return out.buffer.Bytes(), -1, errOutputLimit
	}
	if err == nil {
		return out.buffer.Bytes(), 0, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if message := strings.TrimSpace(stderr.buffer.String()); message != "" {
			err = errors.New(message)
		}
		return out.buffer.Bytes(), exit.ExitCode(), err
	}
	return out.buffer.Bytes(), -1, err
}

func (g *Git) output(ctx context.Context, dir string, args ...string) (string, error) {
	out, _, err := g.run(ctx, dir, 16*1024*1024, nil, args...)
	return string(out), err
}
