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

func TestRoot_PaletteSwitchesFolderByName(t *testing.T) {
	m := paletteRootWithOwnMessage(t)
	var folders []domain.FolderFilter
	for i := 1; i <= 10; i++ {
		folders = append(folders, domain.FolderFilter{ID: i, Title: "Project"})
	}
	folders[0].Title = "Work"
	folders[9].Title = "Overflow"
	m.folderBar.SetFolders(folders)
	m.chatList.SetWindow(0, 5, []project.ChatRow{
		{ID: 1, Title: "A"}, {ID: 2, Title: "B"}, {ID: 3, Title: "C"}, {ID: 4, Title: "D"}, {ID: 5, Title: "E"},
	})
	m.chatList.SetCursor(4)

	// Switch to Work by name (also resets chatlist cursor to top).
	next, _ := m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	m = typePaletteKey(t, m, "Work")
	require.NotEmpty(t, m.Palette().Results())
	assert.Equal(t, "folder.open.1", m.Palette().Results()[0].ID)
	assert.Equal(t, "alt+2", m.Palette().Results()[0].Hint)

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(RootModel)
	assert.Equal(t, 1, m.activeFolder)
	assert.Equal(t, FocusChatList, m.focus)
	assert.Equal(t, 0, m.chatList.Cursor(), "switching folder starts list from top")

	// Switch to 10th folder (beyond Alt+1..9) by name.
	next, _ = m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	m = typePaletteKey(t, m, "Overflow")
	require.NotEmpty(t, m.Palette().Results())
	assert.Equal(t, "folder.open.10", m.Palette().Results()[0].ID)
	assert.Empty(t, m.Palette().Results()[0].Hint)

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(RootModel)
	assert.Equal(t, 10, m.activeFolder)

	// Switch back to All Chats via Russian keyword.
	next, _ = m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m = next.(RootModel)
	m = typePaletteKey(t, m, "папка все чаты")
	require.NotEmpty(t, m.Palette().Results())
	assert.Equal(t, "folder.open.0", m.Palette().Results()[0].ID)
	assert.Equal(t, "alt+1", m.Palette().Results()[0].Hint)

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(RootModel)
	assert.Equal(t, 0, m.activeFolder)
}
