package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sorokin-vladimir/tele/internal/core/project"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/store"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
)

func newNavShortcutsRoot(t *testing.T) RootModel {
	t.Helper()
	st := store.NewMemory()
	rows := make([]project.ChatRow, 0, 5)
	for i := int64(1); i <= 5; i++ {
		title := fmt.Sprintf("Chat %d", i)
		st.SetChat(domain.Chat{ID: i, Title: title, Peer: domain.Peer{ID: i, Type: domain.PeerUser}})
		rows = append(rows, project.ChatRow{ID: i, Title: title, IsUser: true})
	}
	m := newRootInternal(st, 50).WithScreen(ScreenMain)
	m.folderBar.SetFolders([]domain.FolderFilter{
		{ID: 10, Title: "Work"},
		{ID: 20, Title: "Personal"},
	})
	m.chatList.SetWindow(0, len(rows), rows)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m = next.(RootModel)
	next, _ = m.Update(screens.OpenChatMsg{ChatID: 1, Title: "Chat 1"})
	m = next.(RootModel)
	return m
}

func TestRoot_AltNumberAndAltArrowsSwitchFolders(t *testing.T) {
	m := newNavShortcutsRoot(t)
	require.Equal(t, FocusChat, m.focus)
	require.Equal(t, 0, m.activeFolder)

	// Alt+2 opens first real folder ("Work", ID 10).
	next, _ := m.Update(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, 10, m.activeFolder)
	assert.Equal(t, 1, m.folderBar.ActiveIndex())
	assert.Equal(t, FocusChatList, m.focus)

	// Alt+Right steps to next folder ("Personal", ID 20).
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, 20, m.activeFolder)
	assert.Equal(t, 2, m.folderBar.ActiveIndex())

	// Alt+Right at last folder clamps (stays on Personal).
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, 20, m.activeFolder)

	// Alt+Left steps back to Work.
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft, Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, 10, m.activeFolder)

	// Alt+1 returns to All Chats (ID 0).
	next, _ = m.Update(tea.KeyPressMsg{Code: '1', Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, 0, m.activeFolder)
	assert.Equal(t, 0, m.folderBar.ActiveIndex())

	// Out-of-range Alt+9 is a no-op.
	m = m.WithFocus(FocusChat)
	next, _ = m.Update(tea.KeyPressMsg{Code: '9', Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, 0, m.activeFolder)
	assert.Equal(t, FocusChat, m.focus)

	// Switching folder from zen mode reveals the chat list.
	next, _ = m.Update(tea.KeyPressMsg{Code: 'z', Text: "z"})
	m = next.(RootModel)
	require.True(t, m.chatListHidden)
	next, _ = m.Update(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.False(t, m.chatListHidden)
	assert.Equal(t, 10, m.activeFolder)
}

func TestRoot_FolderSwitchResetsChatListToTop(t *testing.T) {
	m := newNavShortcutsRoot(t)
	m = m.WithFocus(FocusChatList)

	// Scroll down in All Chats.
	m.chatList.SetCursor(4)
	require.Equal(t, 4, m.chatList.Cursor())

	// Switch to Work via Alt+2: cursor must reset to 0 immediately.
	next, _ := m.Update(tea.KeyPressMsg{Code: '2', Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, 10, m.activeFolder)
	assert.Equal(t, 0, m.chatList.Cursor())

	// Even when the incoming ChatListReset for the new folder contains the
	// old folder's top chat (ID 1) further down, the cursor stays at row 0.
	newRows := []project.ChatRow{
		{ID: 100, Title: "Work Top"},
		{ID: 101, Title: "Work Second"},
		{ID: 1, Title: "Chat 1"},
	}
	m.chatList.SetWindow(0, len(newRows), newRows)
	assert.Equal(t, 0, m.chatList.Cursor(), "new folder must open from the top rather than following old chat ID")
}

func TestRoot_AltUpDownOpensAdjacentChatsWhilePlainArrowsOnlyBrowse(t *testing.T) {
	m := newNavShortcutsRoot(t)
	require.Equal(t, int64(1), m.currentChatID)

	// Plain Down in chatlist moves cursor without opening Chat 2.
	m = m.WithFocus(FocusChatList)
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = next.(RootModel)
	assert.Equal(t, 1, m.chatList.Cursor())
	assert.Equal(t, int64(1), m.currentChatID, "plain arrow must not open chat")

	// Alt+Down from chatlist (cursor on Chat 2) opens next chat (Chat 3) immediately.
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, int64(3), m.currentChatID)
	assert.Equal(t, FocusChat, m.focus)

	// Alt+Up from chat pane opens previous chat (Chat 2).
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, int64(2), m.currentChatID)
	assert.Equal(t, FocusChat, m.focus)

	// Alt+Up from Chat 2 opens Chat 1; another Alt+Up clamps at Chat 1.
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, int64(1), m.currentChatID)
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyUp, Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, int64(1), m.currentChatID)
}

func TestRoot_AltDownFlushesDraftWhenSwitchingChats(t *testing.T) {
	m := newNavShortcutsRoot(t)
	m.chat.SetComposerValue("unsent draft")

	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyDown, Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.Equal(t, int64(2), m.currentChatID)
	assert.NotNil(t, cmd, "switching chats with Alt+Down flushes the outgoing chat draft")
}

func TestRoot_AltSlashOpensChatSearchFromAnyMainPane(t *testing.T) {
	m := newNavShortcutsRoot(t)

	// In chat pane: plain / opens message search, while Alt+/ opens chat search.
	m = m.WithFocus(FocusChat)
	next, _ := m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	m = next.(RootModel)
	assert.NotNil(t, m.messageSearch)
	assert.Nil(t, m.searchModel)

	// Close message search, then press Alt+/.
	next, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(RootModel)
	if cmd != nil {
		next, _ = m.Update(cmd())
		m = next.(RootModel)
	}
	require.Nil(t, m.messageSearch)

	next, _ = m.Update(tea.KeyPressMsg{Code: '/', Mod: tea.ModAlt})
	m = next.(RootModel)
	assert.NotNil(t, m.searchModel, "Alt+/ opens chat search from chat pane")
	assert.Nil(t, m.messageSearch)

	// Close chat search and verify Alt+/ from chatlist and folders too.
	next, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(RootModel)
	if cmd != nil {
		next, _ = m.Update(cmd())
		m = next.(RootModel)
	}
	require.Nil(t, m.searchModel)
	for _, pane := range []Focus{FocusChatList, FocusFolders} {
		m = m.WithFocus(pane)
		next, _ = m.Update(tea.KeyPressMsg{Code: '/', Mod: tea.ModAlt})
		m = next.(RootModel)
		assert.NotNil(t, m.searchModel, "Alt+/ opens chat search from pane %v", pane)
		next, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
		m = next.(RootModel)
		if cmd != nil {
			next, _ = m.Update(cmd())
			m = next.(RootModel)
		}
		require.Nil(t, m.searchModel)
	}
}

func TestRoot_ChatListVimCountMotionsAndRelativeNumbers(t *testing.T) {
	m := newNavShortcutsRoot(t)
	// Load 12 chats so multi-digit counts (e.g. 10j) can be exercised.
	rows := make([]project.ChatRow, 0, 12)
	for i := int64(1); i <= 12; i++ {
		rows = append(rows, project.ChatRow{ID: i, Title: fmt.Sprintf("Chat %d", i), IsUser: true})
	}
	m.chatList.SetWindow(0, len(rows), rows)
	m.chatList.SetCursor(0)
	m = m.WithFocus(FocusChatList)
	require.Equal(t, int64(1), m.currentChatID)

	// Relative numbers start from cursor row 0: rows show 0, 1, 2, 3...
	lines := strings.Split(xansi.Strip(m.chatList.View()), "\n")
	require.GreaterOrEqual(t, len(lines), 4)
	assert.True(t, strings.HasPrefix(lines[0], " 0 "))
	assert.True(t, strings.HasPrefix(lines[1], " 1 "))
	assert.True(t, strings.HasPrefix(lines[3], " 3 "))

	// 3j moves cursor from 0 -> 3 without opening Chat 4.
	next, _ := m.Update(tea.KeyPressMsg{Code: '3', Text: "3"})
	m = next.(RootModel)
	assert.Equal(t, 3, m.listCount)
	assert.Contains(t, xansi.Strip(m.View().Content), "3…")

	next, _ = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = next.(RootModel)
	assert.Equal(t, 0, m.listCount)
	assert.Equal(t, 3, m.chatList.Cursor())
	assert.Equal(t, int64(1), m.currentChatID, "relative jump only moves cursor, does not open chat")

	// Relative numbers now center on row 3 (3, 2, 1, 0, 1, 2...).
	lines = strings.Split(xansi.Strip(m.chatList.View()), "\n")
	assert.True(t, strings.HasPrefix(lines[0], " 3 "))
	assert.True(t, strings.HasPrefix(lines[2], " 1 "))
	assert.True(t, strings.HasPrefix(lines[3], " 0 "))
	assert.True(t, strings.HasPrefix(lines[4], " 1 "))

	// 2k moves cursor up by 2 (3 -> 1) — verifies '2' acts as count in chatlist.
	next, _ = m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	m = next.(RootModel)
	next, _ = m.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
	m = next.(RootModel)
	assert.Equal(t, 1, m.chatList.Cursor())
	assert.Equal(t, FocusChatList, m.focus)

	// 10↓ uses '0' as part of count 10 (does not jump to folders), moves 1 -> 11.
	next, _ = m.Update(tea.KeyPressMsg{Code: '1', Text: "1"})
	m = next.(RootModel)
	next, _ = m.Update(tea.KeyPressMsg{Code: '0', Text: "0"})
	m = next.(RootModel)
	assert.Equal(t, 10, m.listCount)
	assert.Equal(t, FocusChatList, m.focus)
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = next.(RootModel)
	assert.Equal(t, 11, m.chatList.Cursor())
	assert.Equal(t, int64(1), m.currentChatID)

	// Esc cancels a pending count without changing cursor.
	next, _ = m.Update(tea.KeyPressMsg{Code: '4', Text: "4"})
	m = next.(RootModel)
	require.Equal(t, 4, m.listCount)
	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(RootModel)
	assert.Equal(t, 0, m.listCount)

	// Plain '0' with no pending count still focuses folders.
	next, _ = m.Update(tea.KeyPressMsg{Code: '0', Text: "0"})
	m = next.(RootModel)
	assert.Equal(t, FocusFolders, m.focus)
}

func TestRoot_ChatHeaderShowsLastSeenAndOnline(t *testing.T) {
	m := newNavShortcutsRoot(t)
	now := time.Date(2026, time.December, 24, 16, 30, 0, 0, time.UTC)
	m.now = func() time.Time { return now }

	// Offline with exact timestamp shows relative last-seen text.
	m.chat.SetHeader(screens.ChatHeader{
		ChatID:   1,
		Title:    "Alice",
		IsUser:   true,
		Presence: domain.Presence{Kind: domain.PresenceOffline, LastSeen: now.Add(-5 * time.Minute)},
	})
	assert.Contains(t, xansi.Strip(m.View().Content), "last seen 5m ago")

	// Recently privacy bucket.
	m.chat.SetHeader(screens.ChatHeader{
		ChatID:   1,
		Title:    "Alice",
		IsUser:   true,
		Presence: domain.Presence{Kind: domain.PresenceRecently},
	})
	assert.Contains(t, xansi.Strip(m.View().Content), "last seen recently")

	// Online user shows green dot + online.
	m.chat.SetHeader(screens.ChatHeader{
		ChatID:   1,
		Title:    "Alice",
		IsUser:   true,
		Online:   true,
		Presence: domain.Presence{Kind: domain.PresenceOnline},
	})
	assert.Contains(t, xansi.Strip(m.View().Content), "● online")

	// Group chat shows no presence string.
	m.chat.SetHeader(screens.ChatHeader{
		ChatID:   2,
		Title:    "Team",
		IsUser:   false,
		IsGroup:  true,
		Presence: domain.Presence{Kind: domain.PresenceRecently},
	})
	assert.NotContains(t, xansi.Strip(m.View().Content), "last seen")
}
