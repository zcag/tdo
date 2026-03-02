# Plan — tdo
_Last updated: 2026-03-02_

## Overview
`tdo` is a Go TUI todo client for managing a markdown todo file (~/Sync/vault/todo.md). Core value: fast keyboard-driven access to todos with bi-directional sync to Todoist. MD file is the source of truth; Todoist is a sync target. Built for solo use.

## Stack & approach
- **TUI**: charmbracelet/bubbletea (framework), bubbles (list, textinput, spinner), lipgloss (styling)
- **Config**: ~/.config/tdo/config.toml — md_path, todoist_token
- **MD parser**: custom line scanner, no external parser — format is regular enough
- **Todoist**: REST API v2 via net/http, no SDK
- **Sync state**: local manifest at ~/.local/share/tdo/manifest.json

## Data model
- `Item`: content string, done bool, path []string (full ancestor heading path)
- `Group`: name string, path []string, items []*Item, children []*Group
- `Source` interface: Fetch() / Add() / Complete()
- Group identity = full path (e.g. ["personal", "things"]) — heading names are not unique across the file

## MD file format
- H1/H2/H3 headings define group hierarchy
- `- [ ]` = open item, `- [x]` = done item
- Items carry the heading stack at their position as their path
- Write-back: find target heading by walking path top-down, insert/rewrite lines

## Sync design
- Manifest tracks items seen at last sync (content + path + per-source presence)
- New item in source A not in manifest → add to B
- Item in manifest, gone from A → complete in B
- Symmetric for B→A
- Todoist labels encode full path ("parent/child") — no projects/sections used

## Directory structure
```
cmd/tdo/main.go
internal/
  model/         Item, Group, Source interface
  source/
    markdown/    parser + writer
    todoist/     REST client
  sync/          engine + manifest
  tui/           bubbletea models
docs/
```
