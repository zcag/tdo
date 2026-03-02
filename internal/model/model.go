package model

import "context"

// Item is a single todo entry.
type Item struct {
	Content string
	Done    bool
	Path    []string // full ancestor heading path, e.g. ["personal", "things"]
}

// Group is a heading node in the todo hierarchy.
type Group struct {
	Name     string
	Path     []string // full path including this group's name
	Items    []*Item
	Children []*Group
}

// Source abstracts a backend (markdown file, Todoist, etc.).
type Source interface {
	Fetch(ctx context.Context) ([]*Group, error)
	Add(ctx context.Context, item *Item) error
	Complete(ctx context.Context, item *Item) error
}
