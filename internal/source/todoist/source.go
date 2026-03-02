package todoist

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/cagdas/tdo/internal/model"
)

// mdLink matches Todoist's rich-text link format: [text](url)
var mdLink = regexp.MustCompile(`\[([^\]]*)\]\(([^)]+)\)`)

// normalizeContent strips Todoist's markdown link wrapping back to plain URLs.
// [some text](https://example.com) → https://example.com
func normalizeContent(s string) string {
	return mdLink.ReplaceAllString(s, "$2")
}

const baseURL = "https://api.todoist.com/api/v1"

type Source struct {
	token  string
	client *http.Client
}

type apiTask struct {
	ID          string   `json:"id"`
	Content     string   `json:"content"`
	Labels      []string `json:"labels"`
	IsCompleted bool     `json:"is_completed"`
}

func New(token string) *Source {
	return &Source{token: token, client: &http.Client{}}
}

func (s *Source) Fetch(ctx context.Context) ([]*model.Group, error) {
	tasks, err := s.getTasks(ctx)
	if err != nil {
		return nil, err
	}
	return buildGroups(tasks), nil
}

func (s *Source) Add(ctx context.Context, item *model.Item) error {
	body, _ := json.Marshal(map[string]any{
		"content": item.Content,
		"labels":  []string{strings.Join(item.Path, "/")},
	})
	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/tasks", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("todoist: POST /tasks %d", resp.StatusCode)
	}
	return nil
}

func (s *Source) Complete(ctx context.Context, item *model.Item) error {
	tasks, err := s.getTasks(ctx)
	if err != nil {
		return err
	}
	label := strings.Join(item.Path, "/")
	for _, t := range tasks {
		if normalizeContent(t.Content) == item.Content && hasLabel(t.Labels, label) {
			return s.closeTask(ctx, t.ID)
		}
	}
	return fmt.Errorf("todoist: task not found: %q in %v", item.Content, item.Path)
}

func (s *Source) getTasks(ctx context.Context) ([]apiTask, error) {
	var all []apiTask
	cursor := ""
	for {
		url := baseURL + "/tasks"
		if cursor != "" {
			url += "?cursor=" + cursor
		}
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+s.token)
		resp, err := s.client.Do(req)
		if err != nil {
			return nil, err
		}
		var page struct {
			Results    []apiTask `json:"results"`
			NextCursor *string   `json:"next_cursor"`
		}
		err = json.NewDecoder(resp.Body).Decode(&page)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode/100 != 2 {
			return nil, fmt.Errorf("todoist: GET /tasks %d", resp.StatusCode)
		}
		all = append(all, page.Results...)
		if page.NextCursor == nil {
			break
		}
		cursor = *page.NextCursor
	}
	return all, nil
}

func (s *Source) closeTask(ctx context.Context, id string) error {
	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/tasks/"+id+"/close", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("todoist: POST /tasks/%s/close %d", id, resp.StatusCode)
	}
	return nil
}

// buildGroups reconstructs the group tree from a flat task list.
// Path is encoded as a single label: "Pers/prio" → ["Pers", "prio"].
func buildGroups(tasks []apiTask) []*model.Group {
	groupMap := make(map[string]*model.Group)
	var order []string

	ensure := func(path []string) {
		for i := 1; i <= len(path); i++ {
			key := strings.Join(path[:i], "/")
			if _, ok := groupMap[key]; !ok {
				sub := append([]string{}, path[:i]...)
				groupMap[key] = &model.Group{Name: sub[len(sub)-1], Path: sub}
				order = append(order, key)
			}
		}
	}

	for _, t := range tasks {
		path := pathFromLabels(t.Labels)
		ensure(path)
		key := strings.Join(path, "/")
		groupMap[key].Items = append(groupMap[key].Items, &model.Item{
			Content: normalizeContent(t.Content),
			Done:    t.IsCompleted,
			Path:    path,
		})
	}

	// attach children to parents
	for _, key := range order {
		g := groupMap[key]
		if len(g.Path) == 1 {
			continue
		}
		parentKey := strings.Join(g.Path[:len(g.Path)-1], "/")
		groupMap[parentKey].Children = append(groupMap[parentKey].Children, g)
	}

	var roots []*model.Group
	for _, key := range order {
		if len(groupMap[key].Path) == 1 {
			roots = append(roots, groupMap[key])
		}
	}
	return roots
}

// pathFromLabels finds our encoded path label ("parent/child").
// Falls back to first label as single-level path, then "inbox".
func pathFromLabels(labels []string) []string {
	for _, l := range labels {
		if strings.Contains(l, "/") {
			return strings.Split(l, "/")
		}
	}
	if len(labels) > 0 {
		return []string{labels[0]}
	}
	return []string{"inbox"}
}

func hasLabel(labels []string, label string) bool {
	for _, l := range labels {
		if l == label {
			return true
		}
	}
	return false
}
