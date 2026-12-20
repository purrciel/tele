package components

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"

	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

// CommandItem is one entry in the command palette. ID is opaque to the
// component and handed back when chosen; Category and Keywords only widen what
// the query matches.
type CommandItem struct {
	ID       string
	Title    string
	Category string
	Hint     string
	Keywords string
}

const (
	commandPaletteWidth     = 72
	commandPaletteMaxRows   = 10
	commandPaletteHMargin   = 4
	commandPaletteVMargin   = 4
	commandPalettePlacehold = "type a command…"
)

// CommandPalette is a centred searchable list of commands and actions. It owns
// its query and selection; the root model owns what each ID does.
type CommandPalette struct {
	all      []CommandItem
	filtered []CommandItem
	query    string
	list     *ListView
	width    int
	height   int
}

// NewCommandPalette builds a palette over items for a terminal of width by
// height.
func NewCommandPalette(items []CommandItem, width, height int) *CommandPalette {
	p := &CommandPalette{
		all:    append([]CommandItem(nil), items...),
		list:   NewListView(false),
		width:  width,
		height: height,
	}
	p.refilter()
	return p
}

// SetSize fits the palette to a terminal of width by height.
func (p *CommandPalette) SetSize(width, height int) {
	p.width, p.height = width, height
}

// Query is the current filter text.
func (p *CommandPalette) Query() string { return p.query }

// Results returns the currently matching commands in display order.
func (p *CommandPalette) Results() []CommandItem { return p.filtered }

// Cursor is the selected row in Results.
func (p *CommandPalette) Cursor() int { return p.list.Cursor() }

// Update handles one message. It returns the palette to keep, the chosen
// command ID (empty unless Enter ran one), and whether the palette stays open.
func (p *CommandPalette) Update(msg tea.Msg) (*CommandPalette, string, bool) {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		p.query += msg.Content
		p.refilter()
		return p, "", true
	case tea.KeyPressMsg:
		return p.updateKey(msg)
	}
	return p, "", true
}

func (p *CommandPalette) updateKey(km tea.KeyPressMsg) (*CommandPalette, string, bool) {
	switch keys.NormalizeKey(km.String()) {
	case "esc":
		return p, "", false
	case "enter":
		if len(p.filtered) == 0 {
			return p, "", true
		}
		return p, p.filtered[p.list.Cursor()].ID, false
	case "down", "ctrl+j":
		p.list.MoveDown()
		return p, "", true
	case "up", "ctrl+k":
		p.list.MoveUp()
		return p, "", true
	case "pgdown", "ctrl+d":
		p.list.MoveBy(p.pageStep())
		return p, "", true
	case "pgup", "ctrl+u":
		p.list.MoveBy(-p.pageStep())
		return p, "", true
	case "home":
		p.list.MoveTop()
		return p, "", true
	case "end":
		p.list.MoveBottom()
		return p, "", true
	case "backspace":
		if rs := []rune(p.query); len(rs) > 0 {
			p.query = string(rs[:len(rs)-1])
			p.refilter()
		}
		return p, "", true
	}
	if km.Text != "" {
		p.query += km.Text
		p.refilter()
	}
	return p, "", true
}

func (p *CommandPalette) pageStep() int {
	return max(p.listRows()*2/3, 1)
}

// refilter applies the query to every command, keeping the best matches first
// and the original order between equal scores.
func (p *CommandPalette) refilter() {
	q := strings.ToLower(strings.TrimSpace(p.query))
	if q == "" {
		p.filtered = append([]CommandItem(nil), p.all...)
		p.list.SetCount(len(p.filtered))
		p.list.SetCursor(0)
		return
	}
	tokens := strings.Fields(q)
	type match struct {
		item  CommandItem
		score int
		idx   int
	}
	matches := make([]match, 0, len(p.all))
	for i, it := range p.all {
		title := strings.ToLower(it.Title)
		hay := strings.ToLower(it.Title + " " + it.Category + " " + it.Keywords + " " + it.ID)
		score, ok := commandMatchScore(title, hay, q, tokens)
		if !ok {
			continue
		}
		matches = append(matches, match{item: it, score: score, idx: i})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].idx < matches[j].idx
	})
	p.filtered = make([]CommandItem, len(matches))
	for i, m := range matches {
		p.filtered[i] = m.item
	}
	p.list.SetCount(len(p.filtered))
	p.list.SetCursor(0)
}

func commandMatchScore(title, hay, query string, tokens []string) (int, bool) {
	for _, tok := range tokens {
		if !strings.Contains(hay, tok) {
			return 0, false
		}
	}
	switch {
	case title == query:
		return 100, true
	case strings.HasPrefix(title, query):
		return 80, true
	case strings.Contains(title, query):
		return 60, true
	case strings.Contains(hay, query):
		return 40, true
	}
	return 20, true
}

func (p *CommandPalette) boxWidth() int {
	if p.width <= 0 {
		return commandPaletteWidth
	}
	w := commandPaletteWidth
	if maxW := p.width - commandPaletteHMargin; maxW < w {
		w = maxW
	}
	if w < 24 {
		w = max(p.width-2, 12)
	}
	if w > p.width {
		w = p.width
	}
	return max(w, 12)
}

func (p *CommandPalette) listRows() int {
	rows := commandPaletteMaxRows
	if p.height > 0 {
		avail := p.height - commandPaletteVMargin - 4 // borders, query, separator, hint
		if avail < rows {
			rows = avail
		}
	}
	if rows < 1 {
		rows = 1
	}
	return rows
}

// View renders the palette overlay.
func (p *CommandPalette) View() string {
	w := p.boxWidth()
	inner := w - 2
	rows := p.listRows()

	panel := theme.NewStyle().Background(theme.T().SurfaceHelp).Foreground(theme.T().TextOnSurface)
	dim := theme.S().HelpFaint
	accent := theme.S().HelpKey

	queryLine := p.queryLine(inner, panel, dim, accent)
	sep := dim.Width(inner).MaxWidth(inner).Render(strings.Repeat("─", inner))

	rowFn := func(i int, selected bool) string {
		it := p.filtered[i]
		title := it.Title
		hint := it.Hint
		avail := inner - 2 // one cell padding each side
		if hint != "" {
			hintW := lipgloss.Width(hint)
			if avail-hintW-2 < 1 {
				hint = ""
			} else if lipgloss.Width(title) > avail-hintW-2 {
				title = TruncateText(title, avail-hintW-2)
			}
		} else if lipgloss.Width(title) > avail {
			title = TruncateText(title, avail)
		}
		gap := avail - lipgloss.Width(title) - lipgloss.Width(hint)
		if gap < 0 {
			gap = 0
		}
		// canvas:ok: rowText is rendered by the selected/panel style immediately below.
		rowText := " " + title + strings.Repeat(" ", gap) + hint + " "
		if selected {
			return theme.S().SearchActiveRow.Width(inner).MaxWidth(inner).Render(rowText)
		}
		if hint == "" {
			return panel.Width(inner).MaxWidth(inner).Render(rowText)
		}
		// canvas:ok: rendered by panel below.
		return panel.Render(" "+title+strings.Repeat(" ", gap)) +
			dim.Render(hint+" ")
	}

	var listLines []string
	if len(p.filtered) == 0 {
		listLines = append(listLines, dim.Width(inner).MaxWidth(inner).Render("  no matching commands"))
		for len(listLines) < rows {
			listLines = append(listLines, panel.Width(inner).Render(""))
		}
	} else {
		listLines = p.list.Render(rows, rowFn)
		for len(listLines) < rows {
			listLines = append(listLines, panel.Width(inner).Render(""))
		}
	}

	content := strings.Join(append([]string{queryLine, sep}, listLines...), "\n")
	hint := OverlayHint([][2]string{
		{"↑/↓", "select"},
		{"enter", "run"},
		{"esc", "close"},
	}, theme.T().SurfaceHelp)
	count := fmt.Sprintf("%d/%d", len(p.filtered), len(p.all))
	if len(p.filtered) == 0 {
		count = fmt.Sprintf("0/%d", len(p.all))
	}
	box := RenderBox(content, "Commands", "", hint, dim.Render(count),
		lipgloss.RoundedBorder(), theme.T().BorderOverlay, w, rows+4)

	boxLines := strings.Split(box, "\n")
	for i, l := range boxLines {
		boxLines[i] = theme.S().HelpBg.Render(l)
	}
	return strings.Join(boxLines, "\n")
}

func (p *CommandPalette) queryLine(inner int, panel, dim, accent lipgloss.Style) string {
	const prompt = "> "
	caret := "█"
	budget := inner - lipgloss.Width(prompt) - lipgloss.Width(caret) - 2
	if budget < 1 {
		return panel.Width(inner).MaxWidth(inner).Render(" " + prompt + caret)
	}
	if p.query == "" {
		ph := commandPalettePlacehold
		if lipgloss.Width(ph) > budget {
			ph = xansi.Truncate(ph, budget, "…")
		}
		body := panel.Render(" ") + accent.Render(prompt) + accent.Render(caret) + dim.Render(" "+ph)
		used := 1 + lipgloss.Width(prompt) + lipgloss.Width(caret) + 1 + lipgloss.Width(ph)
		// canvas:ok: rendered by panel.
		return body + panel.Render(strings.Repeat(" ", max(inner-used, 0)))
	}
	text := keepTail(p.query, budget)
	body := panel.Render(" ") + accent.Render(prompt) + panel.Render(text) + accent.Render(caret)
	used := 1 + lipgloss.Width(prompt) + lipgloss.Width(text) + lipgloss.Width(caret)
	// canvas:ok: rendered by panel.
	return body + panel.Render(strings.Repeat(" ", max(inner-used, 0)))
}

// keepTail keeps the end of s visible within width cells, prefixing "…" when
// the head was cut.
func keepTail(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	rs := []rune(s)
	for len(rs) > 0 {
		rs = rs[1:]
		if lipgloss.Width("…"+string(rs)) <= width {
			return "…" + string(rs)
		}
	}
	return "…"
}
