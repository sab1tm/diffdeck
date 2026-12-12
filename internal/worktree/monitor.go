package worktree

import (
	"context"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

type Update struct {
	Repos   []*Snapshot
	Touched map[string]bool
	Status  string
}

type monitor struct {
	git       *Git
	ctx       context.Context
	root      string
	watcher   *fsnotify.Watcher
	dirs      map[string]bool
	repos     map[string]Repository
	snapshots map[string]*Snapshot
	dirty     map[string]bool
	retry     map[string]bool
	pending   map[string]bool
	touched   map[string]bool
}

func (g *Git) Monitor(ctx context.Context, root string, updates chan<- Update) {
	watcher, err := fsnotify.NewWatcher()
	var events <-chan fsnotify.Event
	var failures <-chan error
	if err == nil {
		defer watcher.Close()
		events, failures = watcher.Events, watcher.Errors
	}
	m := monitor{
		git: g, ctx: ctx, root: root, watcher: watcher,
		dirs:      map[string]bool{},
		repos:     map[string]Repository{},
		snapshots: map[string]*Snapshot{},
		dirty:     map[string]bool{},
		retry:     map[string]bool{},
		pending:   map[string]bool{},
		touched:   map[string]bool{},
	}
	m.scan(root)
	m.publish(updates)
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	timer.Stop()
	var deadline time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-events:
			if !ok {
				events = nil
				m.retry[root] = true
				continue
			}
			if !m.handle(event) {
				continue
			}
		case _, ok := <-failures:
			if !ok {
				failures = nil
				continue
			}
			m.scan(root)
		case <-ticker.C:
			if len(m.retry) == 0 {
				continue
			}
			if watcher == nil {
				m.scan(root)
				m.publish(updates)
				continue
			}
			for path := range maps.Clone(m.retry) {
				if repo, ok := m.repos[path]; ok && repo.Err == nil && m.watch(path) {
					m.metadata(repo)
					m.dirty[path] = true
				} else {
					m.scan(path)
				}
			}
		case <-timer.C:
			m.publish(updates)
			deadline = time.Time{}
			continue
		}
		if deadline.IsZero() {
			deadline = time.Now().Add(450 * time.Millisecond)
		}
		timer.Reset(min(150*time.Millisecond, time.Until(deadline)))
	}
}

func (m *monitor) watch(path string) bool {
	return m.watcher != nil && m.watcher.Add(path) == nil
}

func (m *monitor) metadata(repo Repository) {
	if m.watch(repo.Root) {
		delete(m.retry, repo.Root)
	} else {
		m.retry[repo.Root] = true
	}
	for _, dir := range []string{repo.GitDir, repo.CommonDir} {
		if !m.watch(dir) {
			m.retry[repo.Root] = true
		}
	}
	refs := filepath.Join(repo.CommonDir, "refs", "heads")
	filepath.WalkDir(refs, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() && !m.watch(path) {
			m.retry[repo.Root] = true
		}
		return nil
	})
	for _, name := range []string{"refs", "info"} {
		path := filepath.Join(repo.CommonDir, name)
		if _, err := os.Stat(path); err == nil && !m.watch(path) {
			m.retry[repo.Root] = true
		}
	}
}

func (m *monitor) register(repo Repository) {
	m.repos[repo.Root] = repo
	m.dirty[repo.Root] = true
	if repo.Err != nil {
		m.retry[repo.Root] = true
		return
	}
	m.metadata(repo)
}

func (m *monitor) forget(path string) {
	for dir := range m.dirs {
		if Contains(path, dir) {
			if m.watcher != nil {
				_ = m.watcher.Remove(dir)
			}
			delete(m.dirs, dir)
		}
	}
	for root := range m.repos {
		if Contains(path, root) {
			delete(m.repos, root)
			delete(m.snapshots, root)
		}
	}
	for dir := range m.retry {
		if Contains(path, dir) {
			delete(m.retry, dir)
		}
	}
}

func (m *monitor) scan(path string) {
	found := m.git.Discover(m.ctx, path)
	seen := map[string]bool{}
	for _, dir := range found.Dirs {
		seen[dir] = true
		m.dirs[dir] = true
		delete(m.retry, dir)
		if !m.watch(dir) {
			m.retry[dir] = true
		}
	}
	for dir := range m.dirs {
		if Contains(path, dir) && !seen[dir] {
			delete(m.dirs, dir)
		}
	}
	roots := map[string]bool{}
	for _, repo := range found.Repositories {
		roots[repo.Root] = true
		m.register(repo)
	}
	for root := range m.repos {
		if Contains(path, root) && !roots[root] {
			delete(m.repos, root)
			delete(m.snapshots, root)
		}
	}
	for _, failed := range found.Failures {
		m.retry[failed] = true
	}
	m.markOwner(path)
}

func (m *monitor) markOwner(path string) {
	owner := ""
	for root := range m.repos {
		if len(root) > len(owner) && Contains(root, path) {
			owner = root
		}
	}
	if owner != "" {
		m.dirty[owner] = true
	}
}

func (m *monitor) handle(event fsnotify.Event) bool {
	path := filepath.Clean(event.Name)
	if event.Op == fsnotify.Chmod {
		return false
	}
	name := filepath.Base(path)
	parent := filepath.Dir(path)
	metadata := false
	for root, repo := range m.repos {
		if repo.Err != nil {
			continue
		}
		if !Contains(repo.GitDir, path) && !Contains(repo.CommonDir, path) {
			continue
		}
		if path == repo.GitDir || path == repo.CommonDir {
			continue
		}
		metadata = true
		heads := filepath.Join(repo.CommonDir, "refs", "heads")
		branchChanged := Contains(heads, path) && !strings.HasSuffix(name, ".lock")
		headChanged := parent == repo.GitDir && name == "HEAD"
		packed := parent == repo.CommonDir && name == "packed-refs"
		if branchChanged || headChanged || packed {
			if repo.GitDir != filepath.Join(root, ".git") {
				m.markOwner(filepath.Dir(root))
			}
		}
		if branchChanged {
			if event.Has(fsnotify.Create) {
				if info, err := os.Lstat(path); err == nil && info.IsDir() {
					m.metadata(repo)
				}
			}
			m.dirty[root] = true
		} else if headChanged || packed || parent == repo.GitDir && name == "index" || path == filepath.Join(repo.CommonDir, "info", "exclude") {
			m.dirty[root] = true
		}
	}
	if metadata {
		return len(m.dirty) > 0
	}
	if !Contains(m.root, path) {
		return false
	}
	if name == ".git" {
		if _, err := os.Lstat(path); err == nil {
			m.register(m.git.Resolve(m.ctx, parent))
		} else {
			delete(m.repos, parent)
			delete(m.snapshots, parent)
			delete(m.retry, parent)
		}
		m.markOwner(filepath.Dir(parent))
		return true
	}
	if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
		if m.dirs[path] {
			m.forget(path)
		}
	}
	if event.Has(fsnotify.Create) {
		if info, err := os.Lstat(path); err == nil && info.IsDir() {
			m.pending[path] = true
		}
	}
	if len(m.touched) < 8192 {
		m.touched[path] = true
	}
	m.markOwner(path)
	return true
}

func (m *monitor) publish(updates chan<- Update) {
	for path := range m.pending {
		if info, err := os.Lstat(path); err == nil && info.IsDir() {
			m.scan(path)
			m.markOwner(filepath.Dir(path))
		}
	}
	clear(m.pending)
	roots := slices.Sorted(maps.Keys(m.repos))
	update := Update{Touched: m.touched}
	m.touched = make(map[string]bool)
	var dirty []string
	for _, root := range roots {
		if m.dirty[root] {
			if m.repos[root].Err != nil {
				m.register(m.git.Resolve(m.ctx, root))
			}
			dirty = append(dirty, root)
		}
	}
	// Git.slots bounds the number of concurrent Git processes.
	snapshots := make([]Snapshot, len(dirty))
	var wg sync.WaitGroup
	for i, root := range dirty {
		wg.Add(1)
		go func(repo Repository) {
			defer wg.Done()
			snapshots[i] = m.git.Snapshot(m.ctx, repo, roots)
		}(m.repos[root])
	}
	wg.Wait()
	if m.ctx.Err() != nil {
		return
	}
	for i, root := range dirty {
		m.snapshots[root] = &snapshots[i]
	}
	for _, root := range roots {
		update.Repos = append(update.Repos, m.snapshots[root])
	}
	clear(m.dirty)
	if len(m.retry) > 0 {
		update.Status = "Limited file watching · retry every 15s"
	}
	select {
	case updates <- update:
	case <-m.ctx.Done():
	}
}
