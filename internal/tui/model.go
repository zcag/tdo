package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/cagdas/tdo/internal/model"
)

const pollInterval = 2 * time.Second

// ---- styles ----

var (
	cursorStyle  = lipgloss.NewStyle().Reverse(true)
	dimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	doneStyle    = lipgloss.NewStyle().Strikethrough(true).Foreground(lipgloss.Color("240"))
	headerStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("62"))
	activeBorder = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("62"))
	normBorder   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("240"))
)

// ---- focus ----

type focus int

const (
	focusTree focus = iota
	focusList
	focusInput
)

// ---- messages ----

type fetchedMsg struct{ groups []*model.Group }
type errMsg struct{ err error }
type tickMsg struct{}

// ---- model ----

type Model struct {
	src    model.Source
	groups []*model.Group
	items  []*model.Item

	treeCursor int
	itemCursor int

	focus  focus
	width  int
	height int

	input textinput.Model
	err   error
}

func New(src model.Source) Model {
	ti := textinput.New()
	ti.Placeholder = "new item…"
	ti.CharLimit = 200
	return Model{src: src, input: ti}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(fetchCmd(m.src), pollCmd())
}

func fetchCmd(src model.Source) tea.Cmd {
	return func() tea.Msg {
		groups, err := src.Fetch(context.Background())
		if err != nil {
			return errMsg{err}
		}
		return fetchedMsg{groups}
	}
}

func pollCmd() tea.Cmd {
	return tea.Tick(pollInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

// ---- update ----

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.Width = m.itemWidth() - 8

	case fetchedMsg:
		m.groups = flatGroups(msg.groups)
		m.clamp()
		m.syncItems()

	case tickMsg:
		return m, tea.Batch(fetchCmd(m.src), pollCmd())

	case errMsg:
		m.err = msg.err

	case tea.KeyMsg:
		switch m.focus {
		case focusInput:
			return m.updateInput(msg)
		case focusTree:
			return m.updateTree(msg)
		case focusList:
			return m.updateList(msg)
		}
	}
	return m, nil
}

func (m Model) updateTree(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "tab", "l", "right":
		if len(m.items) > 0 {
			m.focus = focusList
		}
	case "j", "down":
		if m.treeCursor < len(m.groups)-1 {
			m.treeCursor++
			m.itemCursor = 0
			m.syncItems()
		}
	case "k", "up":
		if m.treeCursor > 0 {
			m.treeCursor--
			m.itemCursor = 0
			m.syncItems()
		}
	case "g":
		m.treeCursor = 0
		m.itemCursor = 0
		m.syncItems()
	case "G":
		m.treeCursor = len(m.groups) - 1
		m.itemCursor = 0
		m.syncItems()
	}
	return m, nil
}

func (m Model) updateList(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "shift+tab", "h", "left":
		m.focus = focusTree
	case "j", "down":
		if m.itemCursor < len(m.items)-1 {
			m.itemCursor++
		}
	case "k", "up":
		if m.itemCursor > 0 {
			m.itemCursor--
		}
	case "g":
		m.itemCursor = 0
	case "G":
		m.itemCursor = len(m.items) - 1
	case "a":
		m.focus = focusInput
		m.input.Focus()
		return m, textinput.Blink
	case " ", "x":
		return m.doComplete()
	}
	return m, nil
}

func (m Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.input.Reset()
		m.input.Blur()
		m.focus = focusList
		return m, nil
	case "enter":
		val := strings.TrimSpace(m.input.Value())
		m.input.Reset()
		m.input.Blur()
		m.focus = focusList
		if val != "" {
			return m.doAdd(val)
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) doComplete() (tea.Model, tea.Cmd) {
	if m.itemCursor >= len(m.items) {
		return m, nil
	}
	item := m.items[m.itemCursor]
	if item.Done {
		return m, nil
	}
	src := m.src
	return m, func() tea.Msg {
		if err := src.Complete(context.Background(), item); err != nil {
			return errMsg{err}
		}
		groups, err := src.Fetch(context.Background())
		if err != nil {
			return errMsg{err}
		}
		return fetchedMsg{groups}
	}
}

func (m Model) doAdd(content string) (tea.Model, tea.Cmd) {
	g := m.selectedGroup()
	if g == nil {
		return m, nil
	}
	item := &model.Item{Content: content, Path: g.Path}
	src := m.src
	return m, func() tea.Msg {
		if err := src.Add(context.Background(), item); err != nil {
			return errMsg{err}
		}
		groups, err := src.Fetch(context.Background())
		if err != nil {
			return errMsg{err}
		}
		return fetchedMsg{groups}
	}
}

// ---- view ----

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("error: %v\n\nq to quit", m.err)
	}

	if m.width == 0 || m.height == 0 {
		return ""
	}

	innerH := m.height - 3 // 2 border rows + 1 bar
	if innerH < 1 {
		innerH = 1
	}

	tW, iW := m.treeWidth(), m.itemWidth()

	lBorder, rBorder := normBorder, normBorder
	switch m.focus {
	case focusTree:
		lBorder = activeBorder
	case focusList, focusInput:
		rBorder = activeBorder
	}

	lPane := lBorder.Width(tW - 2).Height(innerH).Render(m.renderTree(innerH))
	rPane := rBorder.Width(iW - 2).Height(innerH).Render(m.renderItems(innerH))

	body := lipgloss.JoinHorizontal(lipgloss.Top, lPane, rPane)

	var bar string
	if m.focus == focusInput {
		bar = " " + headerStyle.Render("+") + " " + m.input.View()
	} else {
		bar = dimStyle.Render("  j/k: move  tab/h/l: switch  a: add  x: done  q: quit")
	}

	return lipgloss.JoinVertical(lipgloss.Left, body, bar)
}

func (m Model) renderTree(height int) string {
	if len(m.groups) == 0 {
		return dimStyle.Render("loading…")
	}
	start := clampScroll(m.treeCursor, height, len(m.groups))
	lines := make([]string, 0, height)
	for i := start; i < len(m.groups) && len(lines) < height; i++ {
		g := m.groups[i]
		indent := strings.Repeat(" ", (len(g.Path)-1)*2)

		total, done := directCounts(g)
		var count string
		if total > 0 {
			if done > 0 {
				count = fmt.Sprintf(" %d/%d", done, total)
			} else {
				count = fmt.Sprintf(" %d", total)
			}
		}

		if i == m.treeCursor {
			lines = append(lines, cursorStyle.Render(indent+g.Name+count))
			continue
		}

		name := indent + g.Name
		if len(g.Path) == 1 {
			name = headerStyle.Render(name)
		}
		if count != "" {
			count = dimStyle.Render(count)
		}
		lines = append(lines, name+count)
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderItems(height int) string {
	g := m.selectedGroup()

	var title string
	if g != nil {
		title = headerStyle.Render(strings.Join(g.Path, " › "))
	} else {
		title = dimStyle.Render("—")
	}

	contentH := height - 2 // title + blank separator
	lines := make([]string, 0, height)
	lines = append(lines, title, "")

	if len(m.items) == 0 {
		lines = append(lines, dimStyle.Render("  empty"))
		return strings.Join(lines, "\n")
	}

	start := clampScroll(m.itemCursor, contentH, len(m.items))
	for i := start; i < len(m.items) && len(lines)-2 < contentH; i++ {
		item := m.items[i]
		box := "[ ]"
		if item.Done {
			box = "[x]"
		}
		line := box + " " + item.Content
		switch {
		case item.Done:
			line = doneStyle.Render(line)
		case i == m.itemCursor:
			line = cursorStyle.Render(line)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// ---- helpers ----

func clampScroll(cursor, visible, total int) int {
	if cursor < visible {
		return 0
	}
	start := cursor - visible + 1
	if start+visible > total {
		start = total - visible
	}
	if start < 0 {
		start = 0
	}
	return start
}

func (m *Model) syncItems() {
	g := m.selectedGroup()
	if g == nil {
		m.items = nil
	} else {
		m.items = g.Items
	}
}

func (m *Model) clamp() {
	if len(m.groups) > 0 && m.treeCursor >= len(m.groups) {
		m.treeCursor = len(m.groups) - 1
	}
	if len(m.items) > 0 && m.itemCursor >= len(m.items) {
		m.itemCursor = len(m.items) - 1
	}
}

func (m Model) selectedGroup() *model.Group {
	if m.treeCursor >= len(m.groups) || len(m.groups) == 0 {
		return nil
	}
	return m.groups[m.treeCursor]
}

func (m Model) treeWidth() int {
	w := m.width / 5
	if w < 18 {
		return 18
	}
	if w > 28 {
		return 28
	}
	return w
}

func (m Model) itemWidth() int { return m.width - m.treeWidth() }

func flatGroups(roots []*model.Group) []*model.Group {
	var out []*model.Group
	var walk func([]*model.Group)
	walk = func(gs []*model.Group) {
		for _, g := range gs {
			total, _ := itemCounts(g)
			if total == 0 {
				continue
			}
			out = append(out, g)
			walk(g.Children)
		}
	}
	walk(roots)
	return out
}

// itemCounts returns total and done item counts recursively (used for filtering).
func itemCounts(g *model.Group) (total, done int) {
	for _, item := range g.Items {
		total++
		if item.Done {
			done++
		}
	}
	for _, c := range g.Children {
		t, d := itemCounts(c)
		total += t
		done += d
	}
	return
}

// directCounts returns total and done item counts for a group's direct items only.
func directCounts(g *model.Group) (total, done int) {
	for _, item := range g.Items {
		total++
		if item.Done {
			done++
		}
	}
	return
}
