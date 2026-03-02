package markdown

import (
	"bufio"
	"os"
	"strings"

	"github.com/cagdas/tdo/internal/model"
)

// Parse reads the markdown file at path and returns the root groups.
func Parse(path string) ([]*model.Group, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var roots []*model.Group
	// headingStack holds current open groups at each level [0]=H1 [1]=H2 [2]=H3
	var stack [3]*model.Group

	scanner := bufio.NewScanner(f)

	// skip YAML frontmatter if present
	if scanner.Scan() {
		first := scanner.Text()
		if first == "---" {
			for scanner.Scan() {
				if scanner.Text() == "---" {
					break
				}
			}
		} else {
			// not frontmatter — process the first line normally
			if level, name, ok := parseHeading(first); ok {
				idx := level - 1
				path := buildPath(stack, idx, name)
				g := &model.Group{Name: name, Path: path}
				for i := idx + 1; i < 3; i++ {
					stack[i] = nil
				}
				stack[idx] = g
				if idx == 0 {
					roots = append(roots, g)
				} else if parent := parentGroup(stack, idx); parent != nil {
					parent.Children = append(parent.Children, g)
				} else {
					roots = append(roots, g)
				}
			} else if item, ok := parseItem(first, stack); ok {
				if g := currentGroup(stack); g != nil {
					g.Items = append(g.Items, item)
				}
			}
		}
	}

	for scanner.Scan() {
		line := scanner.Text()

		if level, name, ok := parseHeading(line); ok {
			idx := level - 1
			path := buildPath(stack, idx, name)
			g := &model.Group{Name: name, Path: path}

			// clear deeper levels
			for i := idx + 1; i < 3; i++ {
				stack[i] = nil
			}
			stack[idx] = g

			// attach to parent or roots
			if idx == 0 {
				roots = append(roots, g)
			} else {
				parent := parentGroup(stack, idx)
				if parent != nil {
					parent.Children = append(parent.Children, g)
				} else {
					roots = append(roots, g)
				}
			}
			continue
		}

		if item, ok := parseItem(line, stack); ok {
			g := currentGroup(stack)
			if g != nil {
				g.Items = append(g.Items, item)
			}
		}
	}
	return roots, scanner.Err()
}

func parseHeading(line string) (level int, name string, ok bool) {
	for level = 1; level <= 3; level++ {
		prefix := strings.Repeat("#", level) + " "
		if strings.HasPrefix(line, prefix) {
			return level, strings.TrimSpace(line[len(prefix):]), true
		}
	}
	return 0, "", false
}

func parseItem(line string, stack [3]*model.Group) (*model.Item, bool) {
	trimmed := strings.TrimLeft(line, " \t")
	var done bool
	if strings.HasPrefix(trimmed, "- [ ] ") {
		done = false
	} else if strings.HasPrefix(trimmed, "- [x] ") || strings.HasPrefix(trimmed, "- [X] ") {
		done = true
	} else {
		return nil, false
	}

	content := strings.TrimSpace(trimmed[6:])
	path := currentPath(stack)
	return &model.Item{Content: content, Done: done, Path: path}, true
}

func buildPath(stack [3]*model.Group, idx int, name string) []string {
	var path []string
	for i := 0; i < idx; i++ {
		if stack[i] != nil {
			path = append(path, stack[i].Name)
		}
	}
	return append(path, name)
}

func currentGroup(stack [3]*model.Group) *model.Group {
	for i := 2; i >= 0; i-- {
		if stack[i] != nil {
			return stack[i]
		}
	}
	return nil
}

func currentPath(stack [3]*model.Group) []string {
	g := currentGroup(stack)
	if g == nil {
		return nil
	}
	return g.Path
}

func parentGroup(stack [3]*model.Group, idx int) *model.Group {
	for i := idx - 1; i >= 0; i-- {
		if stack[i] != nil {
			return stack[i]
		}
	}
	return nil
}
