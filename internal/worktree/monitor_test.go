package worktree

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestMonitorRefreshesWorkingCopies(t *testing.T) {
	git, err := NewGit()
	if err != nil {
		t.Fatal(err)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command(git.path, append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.org", "-c", "commit.gpgSign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v %s", args, err, out)
		}
	}
	write := func(path, content string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	a := filepath.Join(root, "a")
	b := filepath.Join(root, "b")
	run(root, "init", "-q", "a")
	write(filepath.Join(a, "file"), "base\n")
	run(a, "add", ".")
	run(a, "commit", "-qm", "base")
	run(a, "worktree", "add", "-qb", "other", b)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	updates := make(chan Update)
	go func() { defer close(done); git.Monitor(ctx, root, updates) }()
	defer func() { cancel(); <-done }()
	wait := func(check func([]*Snapshot) bool) {
		t.Helper()
		timeout := time.After(5 * time.Second)
		var last Update
		for {
			select {
			case last = <-updates:
				if check(last.Repos) {
					return
				}
			case <-timeout:
				for _, s := range last.Repos {
					t.Logf("%+v", s)
				}
				t.Fatal("monitor timeout")
			}
		}
	}
	wait(func(repos []*Snapshot) bool { return len(repos) == 2 })
	write(filepath.Join(a, "tmp"), "changed\n")
	if err := os.Rename(filepath.Join(a, "tmp"), filepath.Join(a, "file")); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(b, "new file.txt"), "new\n")
	wait(func(repos []*Snapshot) bool { return len(repos[0].Changes) == 1 && len(repos[1].Changes) == 1 })
	run(a, "commit", "-qam", "save")
	run(b, "switch", "-qc", "fresh")
	wait(func(repos []*Snapshot) bool {
		return len(repos[0].Changes) == 0 && repos[1].Branch == "fresh" && len(repos[1].Changes) == 1
	})
	run(b, "init", "-q", "nested")
	write(filepath.Join(b, "nested", "data"), "hello")
	wait(func(repos []*Snapshot) bool {
		return len(repos) == 3 && len(repos[1].Changes) == 1 && len(repos[2].Changes) == 1
	})
}
