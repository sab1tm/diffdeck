# DiffDeck

A terminal viewer for uncommitted Git changes across many repositories at once. Point it at a folder, and it finds every repository inside, shows the changed files as a tree and opens a syntax-highlighted diff against `HEAD`. The view refreshes by itself as you edit, commit or switch branches, so it works well in a narrow pane next to the terminal where you or a coding agent are working.

DiffDeck is read-only: it never stages, commits or changes files.

<p>
  <img src="assets/tree.png" alt="Changed files grouped by repository" width="49%">
  <img src="assets/diff.png" alt="Syntax-highlighted diff of a selected file" width="49%">
</p>

## Install

macOS and Linux with Homebrew:

```bash
brew install --cask sab1tm/tap/diffdeck
```

Update with `brew upgrade --cask diffdeck`.

Linux (Debian, Ubuntu and others) or macOS without Homebrew:

```bash
curl -fsSL https://raw.githubusercontent.com/sab1tm/diffdeck/main/install.sh | sh
```

The script installs the latest release to `/usr/local/bin`; run it again to update. Archives are also available on the [Releases](https://github.com/sab1tm/diffdeck/releases) page.

Git must be installed and available on `PATH`.

## Usage

```bash
diffdeck [path]   # defaults to the current folder
diffdeck --version
```

| Key | Tree | Diff |
| --- | --- | --- |
| ↑ / ↓ | Move selection | Previous / next change |
| ← / → | Collapse / expand folder | Scroll horizontally |
| PgUp / PgDn, wheel | Scroll | Scroll |
| Enter, double click | Open diff / toggle folder | |
| Esc | | Back to tree |
| f | Show / hide filtered files | |
| q, Ctrl+C | Quit | Quit |

`.idea`, `node_modules` and `.DS_Store` are hidden by default. Add more names with `DIFFDECK_HIDE=dist,build`.

## Rex

In [Rex](https://www.superlogical.com/rex), the [rex-diffdeck](https://github.com/sab1tm/rex-diffdeck) plugin toggles a DiffDeck pane to the right of the current terminal, for the folder that terminal is in, and offers to install DiffDeck if it is missing.

## License

[MIT](LICENSE)
