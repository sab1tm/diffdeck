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

// version is set at release time with -ldflags "-X main.version=...".
var version = "dev"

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
	if path == "--version" || path == "-v" {
		fmt.Println("diffdeck", version)
		return nil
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
	viewer := ui.New(ctx, root, git, updates)
	viewer.Restore()
	_, err = tea.NewProgram(viewer, tea.WithAltScreen(), tea.WithMouseCellMotion(), tea.WithReportFocus()).Run()
	cancel()
	if err != nil {
		return err
	}
	if err := viewer.Save(); err != nil {
		return fmt.Errorf("save view state: %w", err)
	}
	return nil
}
