package ui_test

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui"
	"github.com/stretchr/testify/assert"
)

func TestRoot_TabCyclesPanes(t *testing.T) {
	m, _ := newRootWithOpenChat(t)
	m = m.WithFocus(ui.FocusChatList)

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = next.(ui.RootModel)
	assert.Equal(t, ui.FocusChat, m.CurrentFocus(), "Tab moves from chats to the open chat")

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = next.(ui.RootModel)
	assert.Equal(t, ui.FocusChatList, m.CurrentFocus(), "Tab wraps back to the chat list without folders")

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	m = next.(ui.RootModel)
	assert.Equal(t, ui.FocusChat, m.CurrentFocus(), "Shift+Tab goes back to the chat")
}

func TestRoot_ArrowKeysSelectMessages(t *testing.T) {
	m, _ := newRootWithOpenChat(t)
	m = m.WithFocus(ui.FocusChat)
	now := time.Now()
	m.Chat().SetMessages([]domain.Message{
		{ID: 10, ChatID: 1, Text: "one", Date: now},
		{ID: 11, ChatID: 1, Text: "two", Date: now},
		{ID: 12, ChatID: 1, Text: "three", Date: now},
	})

	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m = next.(ui.RootModel)
	assert.Equal(t, 11, m.Chat().SelectedMessageID(), "Up selects the message above the newest")

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = next.(ui.RootModel)
	assert.Equal(t, 12, m.Chat().SelectedMessageID(), "Down selects the newer message")
}

func TestRoot_EscClosingChatRevealsHiddenChatList(t *testing.T) {
	m, _ := newRootWithOpenChat(t)
	m = m.WithFocus(ui.FocusChat)
	next, _ := m.Update(tea.KeyPressMsg{Code: 'z', Text: "z"})
	m = next.(ui.RootModel)
	assert.True(t, m.ChatListHidden())

	next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	m = next.(ui.RootModel)
	assert.False(t, m.ChatListHidden(), "closing the open chat brings the list back")
	assert.Equal(t, ui.FocusChatList, m.CurrentFocus())
}

func TestRoot_TabPreservesComposerDraft(t *testing.T) {
	m, _ := newRootWithOpenChat(t)
	m = m.WithFocus(ui.FocusChat)
	next, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = next.(ui.RootModel)
	assert.True(t, m.Chat().ComposerFocused())
	m.Chat().SetComposerValue("черновик")
	for _, want := range []ui.Focus{ui.FocusChatList, ui.FocusChat} {
		next, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
		m = next.(ui.RootModel)
		assert.Equal(t, want, m.CurrentFocus())
		assert.Equal(t, "черновик", m.Chat().ComposerValue())
	}
}
