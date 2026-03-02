package sync

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// ManifestEntry records an item seen at last sync.
type ManifestEntry struct {
	Content  string   `json:"content"`
	Path     []string `json:"path"`
	Done     bool     `json:"done"`
	InA      bool     `json:"in_a"`
	InB      bool     `json:"in_b"`
}

type Manifest struct {
	Entries []ManifestEntry `json:"entries"`
	path    string
}

func loadManifest() (*Manifest, error) {
	p := manifestPath()
	m := &Manifest{path: p}
	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	return m, json.Unmarshal(data, m)
}

func (m *Manifest) save() error {
	if err := os.MkdirAll(filepath.Dir(m.path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.path, data, 0644)
}

func (m *Manifest) find(content string, path []string) (ManifestEntry, bool) {
	key := entryKey(content, path)
	for _, e := range m.Entries {
		if entryKey(e.Content, e.Path) == key {
			return e, true
		}
	}
	return ManifestEntry{}, false
}

func (m *Manifest) upsert(e ManifestEntry) {
	key := entryKey(e.Content, e.Path)
	for i, existing := range m.Entries {
		if entryKey(existing.Content, existing.Path) == key {
			m.Entries[i] = e
			return
		}
	}
	m.Entries = append(m.Entries, e)
}

func entryKey(content string, path []string) string {
	return strings.Join(path, "/") + "|" + content
}

func manifestPath() string {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		base = filepath.Join(os.Getenv("HOME"), ".local", "share")
	}
	return filepath.Join(base, "tdo", "manifest.json")
}
