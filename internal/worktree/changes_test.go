package worktree

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshotUsesWorkingCopy(t *testing.T) {
	git, err := NewGit()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	command := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command(git.path, args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	write := func(dir, name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	command(root, "init", "-q")
	write(root, "staged.txt", "original\n")
	write(root, "-résumé.txt", "before\n")
	command(root, "add", ".")
	command(root, "-c", "user.name=Test", "-c", "user.email=test@example.org", "-c", "commit.gpgSign=false", "commit", "-qm", "Initial")
	write(root, "staged.txt", "staged\n")
	command(root, "add", "staged.txt")
	write(root, "staged.txt", "original\n")
	command(root, "rm", "--", "-résumé.txt")
	write(root, "-résumé.txt", "after\n")

	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	command(child, "init", "-q")
	write(child, "new.txt", "unborn\n")
	command(child, "add", "new.txt")

	ctx := context.Background()
	found := git.Discover(ctx, root)
	if len(found.Repositories) != 2 {
		t.Fatalf("repositories: %v", found.Repositories)
	}
	snapshot := git.Snapshot(ctx, git.Resolve(ctx, root), []string{root, child})
	if snapshot.Err != nil || len(snapshot.Changes) != 1 || snapshot.Changes[0].Path != "-résumé.txt" {
		t.Fatalf("snapshot: %+v", snapshot)
	}
	if counts := snapshot.Changes[0].Counts; counts != (Counts{Added: 1, Deleted: 1}) {
		t.Fatalf("counts: %+v", counts)
	}
	patch, err := git.Diff(ctx, snapshot, snapshot.Changes[0])
	if err != nil || !strings.Contains(patch.Text, "-before\n+after") {
		t.Fatalf("patch: %+v, %v", patch, err)
	}
	snapshot = git.Snapshot(ctx, git.Resolve(ctx, child), []string{root, child})
	if snapshot.Err != nil || len(snapshot.Changes) != 1 || snapshot.Changes[0].Kind != 'A' {
		t.Fatalf("unborn snapshot: %+v", snapshot)
	}
}

func TestNewFilesAndPatchLimit(t *testing.T) {
	git, err := NewGit()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := exec.Command(git.path, "init", "-q", root).Run(); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"data.bin":   "\x00binary",
		"long file":  strings.Repeat("text\n", MaxPatchBytes/4),
		"ignored":    "skip",
		".gitignore": "ignored\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	snapshot := git.Snapshot(ctx, git.Resolve(ctx, root), nil)
	if snapshot.Err != nil || len(snapshot.Changes) != 3 {
		t.Fatalf("%+v", snapshot)
	}
	for _, file := range snapshot.Changes {
		patch, err := git.Diff(ctx, snapshot, file)
		if err != nil {
			t.Fatal(err)
		}
		switch file.Path {
		case "data.bin":
			if !strings.Contains(patch.Text, "Binary files") {
				t.Fatal(patch.Text)
			}
		case "long file":
			if !patch.Truncated || len(patch.Text) != MaxPatchBytes {
				t.Fatal("missing truncation")
			}
		case ".gitignore":
			if !strings.Contains(patch.Text, "+ignored") {
				t.Fatal(patch.Text)
			}
		default:
			t.Fatalf("unexpected path: %s", file.Path)
		}
	}
}

func TestFullFileContextAndOversizedFallback(t *testing.T) {
	git, err := NewGit()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"config", "core.autocrlf", "false"}} {
		if err := exec.Command(git.path, append([]string{"-C", root}, args...)...).Run(); err != nil {
			t.Fatal(err)
		}
	}
	write := func(text string) {
		if err := os.WriteFile(filepath.Join(root, "example"), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	for _, size := range []int{20, MaxPatchBytes / 4} {
		prefix := "first\n" + strings.Repeat("context\n", size)
		suffix := strings.Repeat("context\n", 20) + "last\n"
		write(prefix + "old\n" + suffix)
		for _, args := range [][]string{{"add", "example"}, {"-c", "user.name=Test", "-c", "user.email=test@example.org", "-c", "commit.gpgSign=false", "commit", "-qm", "base"}} {
			if err := exec.Command(git.path, append([]string{"-C", root}, args...)...).Run(); err != nil {
				t.Fatal(err)
			}
		}
		write(prefix + "new\n" + suffix)
		snapshot := git.Snapshot(ctx, git.Resolve(ctx, root), nil)
		patch, err := git.Diff(ctx, snapshot, Change{Path: "example", Kind: 'M'})
		if err != nil || !strings.Contains(patch.Text, "-old\n+new") {
			t.Fatalf("missing edit: %v", err)
		}
		if size == 20 && (!strings.Contains(patch.Text, " first\n") || !strings.Contains(patch.Text, " last\n")) {
			t.Fatal("incomplete context")
		}
		if patch.Truncated != (size > 20) {
			t.Fatal("wrong truncation status")
		}
	}
}
