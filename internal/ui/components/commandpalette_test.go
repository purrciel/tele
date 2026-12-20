package components_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/ui/components"
)

func paletteTestItems() []components.CommandItem {
	return []components.CommandItem{
		{ID: "search.chats", Title: "Search chats", Category: "Search", Hint: "/", Keywords: "find dialog"},
		{ID: "msg.edit", Title: "Edit message", Category: "Message", Hint: "e", Keywords: "change modify own"},
		{ID: "msg.reply", Title: "Reply to message", Category: "Message", Hint: "r", Keywords: "answer quote"},
		{ID: "view.zen", Title: "Toggle chat list (zen mode)", Category: "View", Hint: "z", Keywords: "hide sidebar"},
		{ID: "app.help", Title: "Keyboard shortcuts", Category: "App", Hint: "?", Keywords: "help keys"},
	}
}

func typePalette(t *testing.T, p *components.CommandPalette, text string) *components.CommandPalette {
	t.Helper()
	for _, r := range text {
		next, chosen, open := p.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		require.True(t, open)
		require.Empty(t, chosen)
		p = next
	}
	return p
}

func paletteIDs(p *components.CommandPalette) []string {
	ids := make([]string, 0, len(p.Results()))
	for _, it := range p.Results() {
		ids = append(ids, it.ID)
	}
	return ids
}

func TestCommandPalette_FiltersByTitleKeywordsAndCategory(t *testing.T) {
	p := components.NewCommandPalette(paletteTestItems(), 80, 24)
	require.Len(t, p.Results(), 5, "empty query lists every command")

	p = typePalette(t, p, "edit")
	assert.Equal(t, []string{"msg.edit"}, paletteIDs(p))

	p = components.NewCommandPalette(paletteTestItems(), 80, 24)
	p = typePalette(t, p, "sidebar")
	assert.Equal(t, []string{"view.zen"}, paletteIDs(p), "keywords are searchable")

	p = components.NewCommandPalette(paletteTestItems(), 80, 24)
	p = typePalette(t, p, "message")
	assert.Contains(t, paletteIDs(p), "msg.edit")
	assert.Contains(t, paletteIDs(p), "msg.reply")

	p = components.NewCommandPalette(paletteTestItems(), 80, 24)
	p = typePalette(t, p, "reply msg")
	assert.Equal(t, []string{"msg.reply"}, paletteIDs(p), "all words must match")
}

func TestCommandPalette_BackspaceUpdatesFilter(t *testing.T) {
	p := components.NewCommandPalette(paletteTestItems(), 80, 24)
	p = typePalette(t, p, "editx")
	require.Empty(t, p.Results())

	next, chosen, open := p.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	require.True(t, open)
	assert.Empty(t, chosen)
	p = next
	assert.Equal(t, "edit", p.Query())
	assert.Equal(t, []string{"msg.edit"}, paletteIDs(p))
}

func TestCommandPalette_EnterRunsSelectedAndCloses(t *testing.T) {
	p := components.NewCommandPalette(paletteTestItems(), 80, 24)
	p = typePalette(t, p, "edit")

	_, chosen, open := p.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Equal(t, "msg.edit", chosen)
	assert.False(t, open, "running a command closes the palette")
}

func TestCommandPalette_EscClosesWithoutChoice(t *testing.T) {
	p := components.NewCommandPalette(paletteTestItems(), 80, 24)
	_, chosen, open := p.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	assert.Empty(t, chosen)
	assert.False(t, open)
}

func TestCommandPalette_ArrowNavigationChoosesRow(t *testing.T) {
	p := components.NewCommandPalette(paletteTestItems(), 80, 24)
	require.Equal(t, 0, p.Cursor())

	next, _, _ := p.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	p = next
	assert.Equal(t, 1, p.Cursor())

	next, _, _ = p.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	p = next
	assert.Equal(t, 0, p.Cursor())

	next, _, _ = p.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	p = next
	assert.Equal(t, 4, p.Cursor())

	next, _, _ = p.Update(tea.KeyPressMsg{Code: tea.KeyHome})
	p = next
	assert.Equal(t, 0, p.Cursor())

	next, _, _ = p.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	p = next
	_, chosen, open := p.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.False(t, open)
	assert.Equal(t, "msg.edit", chosen)
}

func TestCommandPalette_EmptyResultsStayOpen(t *testing.T) {
	p := components.NewCommandPalette(paletteTestItems(), 80, 24)
	p = typePalette(t, p, "zzzz")
	require.Empty(t, p.Results())

	_, chosen, open := p.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assert.Empty(t, chosen)
	assert.True(t, open, "enter on no matches leaves the palette open")
}

func TestCommandPalette_PasteAppendsQuery(t *testing.T) {
	p := components.NewCommandPalette(paletteTestItems(), 80, 24)
	next, _, open := p.Update(tea.PasteMsg{Content: "edit"})
	require.True(t, open)
	assert.Equal(t, "edit", next.Query())
	assert.Equal(t, []string{"msg.edit"}, paletteIDs(next))
}

func TestCommandPalette_ViewFitsTerminal(t *testing.T) {
	p := components.NewCommandPalette(paletteTestItems(), 80, 24)
	view := p.View()
	assert.Contains(t, view, "Commands")
	assert.Contains(t, view, "type a command")

	p = typePalette(t, p, "edit")
	view = p.View()
	assert.Contains(t, view, "Edit message")
	assert.Contains(t, view, "e")
	for _, line := range strings.Split(view, "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 72)
	}
	assert.LessOrEqual(t, len(strings.Split(view, "\n")), 14)

	p.SetSize(40, 12)
	view = p.View()
	for _, line := range strings.Split(view, "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 40)
	}
	assert.LessOrEqual(t, len(strings.Split(view, "\n")), 12)
}
