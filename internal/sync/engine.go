package sync

import (
	"context"
	"regexp"

	"github.com/cagdas/tdo/internal/model"
)

// mdLink normalizes Todoist rich-text links back to plain URLs.
var mdLink = regexp.MustCompile(`\[([^\]]*)\]\(([^)]+)\)`)

func normalizeContent(s string) string {
	return mdLink.ReplaceAllString(s, "$2")
}

// Sync performs a bi-directional sync between source A and source B.
// A is treated as primary (e.g. markdown), B as secondary (e.g. Todoist).
func Sync(ctx context.Context, a, b model.Source) error {
	manifest, err := loadManifest()
	if err != nil {
		return err
	}

	groupsA, err := a.Fetch(ctx)
	if err != nil {
		return err
	}
	groupsB, err := b.Fetch(ctx)
	if err != nil {
		return err
	}

	itemsA := flattenItems(groupsA)
	itemsB := flattenItems(groupsB)

	// index current B items for fast lookup
	inB := make(map[string]bool, len(itemsB))
	for _, item := range itemsB {
		inB[entryKey(item.Content, item.Path)] = true
	}

	// A → B
	for _, item := range itemsA {
		prev, known := manifest.find(item.Content, item.Path)
		if !known {
			if err := b.Add(ctx, item); err != nil {
				return err
			}
			manifest.upsert(ManifestEntry{
				Content: item.Content, Path: item.Path, Done: item.Done,
				InA: true, InB: true,
			})
		} else if item.Done && !prev.Done {
			if err := b.Complete(ctx, item); err != nil {
				return err
			}
			prev.Done = true
			manifest.upsert(prev)
		}
	}

	// B → A: new items
	for _, item := range itemsB {
		prev, known := manifest.find(item.Content, item.Path)
		if !known {
			if err := a.Add(ctx, item); err != nil {
				return err
			}
			manifest.upsert(ManifestEntry{
				Content: item.Content, Path: item.Path, Done: item.Done,
				InA: true, InB: true,
			})
		} else if item.Done && !prev.Done {
			// item is still returned by B but marked done (fallback)
			if err := a.Complete(ctx, item); err != nil {
				return err
			}
			prev.Done = true
			manifest.upsert(prev)
		}
	}

	// B → A: completions — items that were in B but have now disappeared
	// (Todoist removes completed tasks from the active task list)
	for i, entry := range manifest.Entries {
		if !entry.InB || entry.Done {
			continue
		}
		if !inB[entryKey(entry.Content, entry.Path)] {
			item := &model.Item{Content: normalizeContent(entry.Content), Path: entry.Path}
			if err := a.Complete(ctx, item); err != nil {
				return err
			}
			manifest.Entries[i].Done = true
			manifest.Entries[i].Content = item.Content // store normalized form
		}
	}

	return manifest.save()
}

func flattenItems(groups []*model.Group) []*model.Item {
	var items []*model.Item
	var walk func([]*model.Group)
	walk = func(gs []*model.Group) {
		for _, g := range gs {
			items = append(items, g.Items...)
			walk(g.Children)
		}
	}
	walk(groups)
	return items
}
