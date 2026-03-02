# Decisions — tdo

- 2026-03-02: [scope] Todoist sync deferred until after MD source is solid; still MVP
- 2026-03-02: [tech] Todoist labels encode full group path ("parent/child") — no projects or sections to avoid Todoist-specific leakage
- 2026-03-02: [tech] Sync uses a local manifest file for item identity — no IDs embedded in MD
- 2026-03-02: [clarified] Group identity = full ancestor path ([]string), not heading text — same heading name can appear under different parents
- 2026-03-02: [tech] MD write-back: targeted line insert/rewrite by walking heading path, not full file reconstruction
- 2026-03-02: [tech] MD parser: custom line scanner (no external markdown parser)
- 2026-03-02: [tech] Todoist via REST API v2 + net/http, no SDK
- 2026-03-02: [tech] Stack: Go, bubbletea, bubbles, lipgloss, BurntSushi/toml
- 2026-03-02: [clarified] Project name: tdo
- 2026-03-02: [tech] TUI: two-pane layout (group tree left, item list right), focus via tab/h/l
- 2026-03-02: [tech] Quick-add is inline textinput in TUI (`a` key), not a separate screen
- 2026-03-02: [tech] `tdo sync` is a CLI subcommand — not auto-run on launch
