# tdo

Keyboard-driven TUI for a markdown todo file, with optional bi-directional sync to Todoist.

## Install

```sh
go install github.com/cagdas/tdo@latest
# or from source:
make install
```

## Config

`~/.config/tdo/config.toml`

```toml
md_path = "~/path/to/todo.md"

# optional — only needed for `tdo sync`
# todoist_token = "your-api-token"
```

Get your Todoist API token at **todoist.com → Settings → Integrations → Developer**.

## Usage

```
tdo           open TUI
tdo sync      sync markdown file ↔ Todoist
tdo --help
```

## TUI keys

| Key | Action |
|-----|--------|
| `j` / `k` | move up/down |
| `tab` / `l` | focus item list |
| `h` | focus group tree |
| `a` | add item to selected group |
| `x` / `space` | mark item done |
| `g` / `G` | jump to top / bottom |
| `q` | quit |

## Markdown format

H1/H2/H3 headings define the group hierarchy. Standard GFM checkboxes for items.

```markdown
# Work

## today
- [ ] fix the bug
- [x] write tests

### backlog
- [ ] refactor auth
```

## Sync

`tdo sync` does a bi-directional diff between the markdown file and Todoist:

- New item in either source → added to the other
- Item completed in either source → completed in the other

State is tracked in `~/.local/share/tdo/manifest.json`. The markdown file is the source of truth — Todoist is a sync target. Group paths are encoded as Todoist labels (`Work/today`).
