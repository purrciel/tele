package ui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/core/project"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
)

func paletteRootWithOwnMessage(t *testing.T) RootModel {
	t.Helper()
	st := store.NewMemory()
	st.SetChat(domain.Chat{ID: 1, Title: "Alice", Peer: domain.Peer{ID: 1, Type: domain.PeerUser}})
	m := newRootInternal(st, 50)
	m = m.WithScreen(ScreenMain)
	next, _ := m.Update(screens.OpenChatMsg{ChatID: 1, Title: "Alice"})
	m = next.(RootModel)
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(RootModel)
	msgs := []domain.Message{{ID: 10, ChatID: 1, IsOut: true, Text: "hello", Date: time.Now()}}
	m.chatMsgs = msgs
	m.chat.SetMessages(msgs)
	m.chatList.SetWindow(0, 1, []project.ChatRow{{ID: 1, Title: "Alice", IsUser: true}})
	m = m.WithFocus(FocusChat)
	return m
}

func typePaletteKey(t *testing.T, m RootModel, text string) RootModel {
	t.Helper()
	for _, r := range text {
		next, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = next.(RootModel)
	}
	return m
}

func TestRoot_CtrlPOpensCommandPaletteAndEscCloses(t *testing.T) {
	m := paletteRootWithOwnMessage(t)
	assert.Equal(t, keys.ActionCommandPalette, m.keyMap.Resolve(keys.ContextGlobal, "ctrl+p"))

	next, _ := m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	require.True(t, m.PaletteOpen())
	assert.Contains(t, m.View().Content, "Commands")

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(RootModel)
	assert.False(t, m.PaletteOpen())
}

func TestRoot_PaletteRunsEditCommandOnSelectedOwnMessage(t *testing.T) {
	m := paletteRootWithOwnMessage(t)
	next, _ := m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	m = typePaletteKey(t, m, "edit")
	require.NotNil(t, m.Palette())
	assert.Equal(t, "edit", m.Palette().Query())
	require.NotEmpty(t, m.Palette().Results())
	assert.Equal(t, "msg.edit", m.Palette().Results()[0].ID)

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(RootModel)
	assert.False(t, m.PaletteOpen())
	assert.Equal(t, keys.ModeInsert, m.VimMode())
	assert.Equal(t, 10, m.Chat().EditMsgID())
}

func TestRoot_PaletteHidesMessageActionsOutsideChat(t *testing.T) {
	m := paletteRootWithOwnMessage(t).WithFocus(FocusChatList)
	next, _ := m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	m = typePaletteKey(t, m, "edit")
	assert.Empty(t, m.Palette().Results(), "message actions belong to the focused chat pane")

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(RootModel)
	next, _ = m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	m = typePaletteKey(t, m, "прочитано")
	require.NotEmpty(t, m.Palette().Results())
	assert.Equal(t, "chatlist.read", m.Palette().Results()[0].ID, "Russian keywords find chat actions")
}

func TestRoot_PaletteMatchesRussianKeywordsInChat(t *testing.T) {
	m := paletteRootWithOwnMessage(t)
	next, _ := m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	m = typePaletteKey(t, m, "редакт")
	require.NotEmpty(t, m.Palette().Results())
	assert.Equal(t, "msg.edit", m.Palette().Results()[0].ID)
}

func TestRoot_PaletteAcceptsPastedQuery(t *testing.T) {
	m := paletteRootWithOwnMessage(t)
	next, _ := m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)

	next, _ = m.Update(tea.PasteMsg{Content: "edit"})
	m = next.(RootModel)
	require.True(t, m.PaletteOpen())
	assert.Equal(t, "edit", m.Palette().Query())
	require.NotEmpty(t, m.Palette().Results())
	assert.Equal(t, "msg.edit", m.Palette().Results()[0].ID)
}

func TestRoot_PaletteOpensFromInsertModeAndKeepsComposer(t *testing.T) {
	m := paletteRootWithOwnMessage(t)
	next, _ := m.Update(tea.KeyPressMsg{Code: 'i', Text: "i"})
	m = next.(RootModel)
	require.Equal(t, keys.ModeInsert, m.VimMode())

	next, _ = m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	require.True(t, m.PaletteOpen())
	assert.Equal(t, keys.ModeInsert, m.VimMode())

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(RootModel)
	assert.False(t, m.PaletteOpen())
	assert.Equal(t, keys.ModeInsert, m.VimMode(), "closing the palette returns to writing")
}

func TestRoot_PaletteRunsGlobalCommands(t *testing.T) {
	m := paletteRootWithOwnMessage(t)

	next, _ := m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	m = typePaletteKey(t, m, "zen")
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(RootModel)
	assert.False(t, m.PaletteOpen())
	assert.True(t, m.ChatListHidden(), "zen command toggles the chat list")

	next, _ = m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	m = typePaletteKey(t, m, "shortcuts")
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(RootModel)
	assert.False(t, m.PaletteOpen())
	assert.NotNil(t, m.help, "keyboard shortcuts command opens help")
}
