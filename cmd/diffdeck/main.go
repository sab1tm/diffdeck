package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"diffdeck/internal/ui"
	"diffdeck/internal/worktree"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "diffdeck:", err)
		os.Exit(1)
	}
}

func run() error {
	path := "."
	if len(os.Args) > 2 {
		return fmt.Errorf("usage: diffdeck [path]")
	}
	if len(os.Args) == 2 {
		path = os.Args[1]
	}
	root, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	info, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	git, err := worktree.NewGit()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	updates := make(chan worktree.Update)
	go git.Monitor(ctx, root, updates)
	_, err = tea.NewProgram(ui.New(ctx, root, git, updates), tea.WithAltScreen(), tea.WithMouseCellMotion()).Run()
	return err
}
