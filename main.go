package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/cagdas/tdo/internal/config"
	"github.com/cagdas/tdo/internal/source/markdown"
	"github.com/cagdas/tdo/internal/source/todoist"
	synctdo "github.com/cagdas/tdo/internal/sync"
	"github.com/cagdas/tdo/internal/tui"
)

const usage = `tdo — keyboard-driven todo TUI backed by a markdown file

Usage:
  tdo           launch the TUI
  tdo sync      sync with Todoist (requires todoist_token in config)

Options:
  -h, --help    show this help

Config: ~/.config/tdo/config.toml
  md_path       = "/path/to/todo.md"
  todoist_token = "your-token"   # optional, needed for sync
`

func main() {
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flag.Parse()

	args := flag.Args()
	if len(args) > 0 {
		switch args[0] {
		case "sync":
			syncCmd(args[1:])
		default:
			fmt.Fprintf(os.Stderr, "unknown command: %s\n\n%s", args[0], usage)
			os.Exit(1)
		}
		return
	}

	cfg := mustConfig()
	src := markdown.New(cfg.MDPath)
	m := tui.New(src)
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func syncCmd(args []string) {
	fs := flag.NewFlagSet("sync", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: tdo sync\n\nSync markdown file with Todoist.")
	}
	fs.Parse(args)

	cfg := mustConfig()
	if cfg.TodoistToken == "" {
		fmt.Fprintln(os.Stderr, "todoist_token not set in config.toml")
		os.Exit(1)
	}

	md := markdown.New(cfg.MDPath)
	td := todoist.New(cfg.TodoistToken)

	fmt.Println("syncing…")
	if err := synctdo.Sync(context.Background(), md, td); err != nil {
		fmt.Fprintln(os.Stderr, "sync:", err)
		os.Exit(1)
	}
	fmt.Println("done")
}

func mustConfig() *config.Config {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
	if cfg.MDPath == "" {
		fmt.Fprintln(os.Stderr, "md_path not set in config.toml (~/.config/tdo/config.toml)")
		os.Exit(1)
	}
	return cfg
}
