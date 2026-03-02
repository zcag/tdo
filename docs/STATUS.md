# Status — tdo
_Last updated: 2026-03-02_

## What we're building
Go TUI todo client (`tdo`) backed by a markdown file, with bi-directional sync to Todoist via a manifest-based sync engine.

## What's next
**Blockers**
- none

**Tasks**
- [build] Todoist source (REST API v2, labels encode path, implements Source)
- [clarify] Confirm real todo.md format before end-to-end parser test

## Current state
- Full project structure implemented and building cleanly
- `internal/model` — Item, Group, Source interface
- `internal/config` — TOML loader (md_path, todoist_token, XDG paths)
- `internal/source/markdown` — parser (line scanner), writer (targeted insert/complete), Source impl
- `internal/sync` — manifest (JSON at ~/.local/share/tdo/manifest.json), symmetric diff engine
- `internal/tui` — two-pane bubbletea TUI: group tree (left) + item list (right), quick-add (`a`), toggle done (`space`), focus switch (`tab`/`h`/`l`)
- `cmd/tdo/main.go` — boots TUI; `tdo sync` stub wired, awaits Todoist source

## Open questions
- none
