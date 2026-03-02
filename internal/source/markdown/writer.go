package markdown

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cagdas/tdo/internal/model"
)

// AddItem inserts a new unchecked item under the heading described by item.Path.
func AddItem(path string, item *model.Item) error {
	lines, err := readLines(path)
	if err != nil {
		return err
	}
	idx, depth := findHeadingEnd(lines, item.Path)
	if idx < 0 {
		return fmt.Errorf("group not found: %v", item.Path)
	}
	entry := fmt.Sprintf("%s- [ ] %s", strings.Repeat("  ", depth), item.Content)
	lines = insert(lines, idx, entry)
	return writeLines(path, lines)
}

// CompleteItem marks the first matching open item as done.
func CompleteItem(path string, item *model.Item) error {
	lines, err := readLines(path)
	if err != nil {
		return err
	}
	inSection := false
	sectionDepth := len(item.Path)

	for i, line := range lines {
		if level, _, ok := parseHeading(line); ok {
			if level <= sectionDepth {
				// check if we've entered the right heading chain
				inSection = matchesPath(lines, i, item.Path)
			} else if inSection && level > sectionDepth {
				// sub-heading within section, still in section
			} else {
				inSection = false
			}
			continue
		}
		if inSection && isOpenItem(line, item.Content) {
			lines[i] = strings.Replace(line, "- [ ] ", "- [x] ", 1)
			return writeLines(path, lines)
		}
	}
	return fmt.Errorf("item not found: %q in %v", item.Content, item.Path)
}

// findHeadingEnd returns the line index just after the last item under the target
// heading (so we can append), and the heading depth (0-based nesting for indent).
func findHeadingEnd(lines []string, path []string) (insertIdx int, depth int) {
	if len(path) == 0 {
		return -1, 0
	}
	targetLevel := len(path)
	depth = targetLevel - 1

	// find the final heading in path
	inPath := 0
	headingLine := -1

	for i, line := range lines {
		level, name, ok := parseHeading(line)
		if !ok {
			continue
		}
		if level == inPath+1 && name == path[inPath] {
			inPath++
			if inPath == targetLevel {
				headingLine = i
				break
			}
		} else if level <= inPath {
			inPath = 0
			// retry this line
			if level == 1 && name == path[0] {
				inPath = 1
				headingLine = i
			}
		}
	}
	if headingLine < 0 {
		return -1, 0
	}

	// scan forward: find last item line or blank line before next same-or-higher heading
	insertIdx = headingLine + 1
	for i := headingLine + 1; i < len(lines); i++ {
		line := lines[i]
		if level, _, ok := parseHeading(line); ok && level <= targetLevel {
			break
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- [ ]") || strings.HasPrefix(trimmed, "- [x]") || strings.HasPrefix(trimmed, "- [X]") {
			insertIdx = i + 1
		} else if trimmed != "" {
			insertIdx = i + 1
		}
	}
	return insertIdx, depth
}

func matchesPath(lines []string, headingIdx int, path []string) bool {
	// Walk backwards collecting heading names up to len(path) levels
	targetLevel := len(path)
	level, name, ok := parseHeading(lines[headingIdx])
	if !ok || level != targetLevel || name != path[targetLevel-1] {
		return false
	}
	remaining := path[:targetLevel-1]
	if len(remaining) == 0 {
		return true
	}
	for i := headingIdx - 1; i >= 0; i-- {
		l, n, ok := parseHeading(lines[i])
		if !ok {
			continue
		}
		if l == len(remaining) && n == remaining[len(remaining)-1] {
			remaining = remaining[:len(remaining)-1]
			if len(remaining) == 0 {
				return true
			}
		}
	}
	return false
}

func isOpenItem(line, content string) bool {
	trimmed := strings.TrimLeft(line, " \t")
	return strings.HasPrefix(trimmed, "- [ ] ") && strings.TrimSpace(trimmed[6:]) == content
}

func insert(lines []string, idx int, line string) []string {
	lines = append(lines, "")
	copy(lines[idx+1:], lines[idx:])
	lines[idx] = line
	return lines
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func writeLines(path string, lines []string) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tdo-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	w := bufio.NewWriter(f)
	for _, l := range lines {
		fmt.Fprintln(w, l)
	}
	if err := w.Flush(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	f.Close()
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}
