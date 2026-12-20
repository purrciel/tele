package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/sorokin-vladimir/tele/internal/ui/components"
	"github.com/sorokin-vladimir/tele/internal/ui/layout"
)

// foldersSidebarW is the fixed width of the folders sidebar box (mirrors the
// literal used in root_view.go and the WindowSizeMsg handler).
const foldersSidebarW = 18

// paneLayout holds the on-screen content rectangles (inside the pane borders)
// of the main-screen panes. It is the single source of truth for pane geometry,
// shared by the resize plumbing and mouse hit-testing.
type paneLayout struct {
	hasFolders bool
	folders    components.Rect // valid only when hasFolders is true
	chatList   components.Rect
	messages   components.Rect // message-list sub-rect of the chat pane
	composer   components.Rect // composer sub-rect of the chat pane
	statusBar  components.Rect
}

// computeLayout returns the content rectangles of the main-screen panes for a
// terminal of the given size. composerHeight is the composer's visual height in
// rows. Each pane is drawn in a bordered box, so its content rect is inset by
// one cell on every side; the pane content height is height-3 (one status-bar
// row plus a top and bottom border).
func computeLayout(width, height, composerHeight int, folderBarVisible bool) paneLayout {
	return computeLayoutWith(width, height, composerHeight, folderBarVisible, false)
}

// computeLayoutWith is computeLayout with the zen-mode layout: when
// chatListHidden is true the chat pane fills the window and the folder and
// chat-list rectangles are empty.
func computeLayoutWith(width, height, composerHeight int, folderBarVisible, chatListHidden bool) paneLayout {
	contentH := height - 3
	if contentH < 0 {
		contentH = 0
	}
	msgH := contentH - composerHeight
	if msgH < 0 {
		msgH = 0
	}
	lay := paneLayout{
		hasFolders: folderBarVisible && !chatListHidden,
		statusBar:  components.Rect{Top: height - 1, Left: 0, Height: 1, Width: width},
	}
	switch {
	case chatListHidden:
		lay.messages = components.Rect{Top: 1, Left: 1, Height: msgH, Width: max(width-2, 0)}
		lay.composer = components.Rect{Top: 1 + msgH, Left: 1, Height: composerHeight, Width: max(width-2, 0)}
	case folderBarVisible:
		_, chatlistW, chatW := layout.SplitThree(width, foldersSidebarW, 0.30)
		chatListLeft := foldersSidebarW
		chatLeft := foldersSidebarW + chatlistW
		lay.folders = components.Rect{Top: 1, Left: 1, Height: contentH, Width: foldersSidebarW - 2}
		lay.chatList = components.Rect{Top: 1, Left: chatListLeft + 1, Height: contentH, Width: chatlistW - 2}
		lay.messages = components.Rect{Top: 1, Left: chatLeft + 1, Height: msgH, Width: chatW - 2}
		lay.composer = components.Rect{Top: 1 + msgH, Left: chatLeft + 1, Height: composerHeight, Width: chatW - 2}
	default:
		leftW, rightW := layout.SplitHorizontal(width, height, 0.30)
		chatLeft := leftW
		lay.chatList = components.Rect{Top: 1, Left: 1, Height: contentH, Width: leftW - 2}
		lay.messages = components.Rect{Top: 1, Left: chatLeft + 1, Height: msgH, Width: rightW - 2}
		lay.composer = components.Rect{Top: 1 + msgH, Left: chatLeft + 1, Height: composerHeight, Width: rightW - 2}
	}
	return lay
}

// layout is the model's current pane geometry.
func (m RootModel) layout() paneLayout {
	return computeLayoutWith(m.width, m.height, m.chat.ComposerHeight(),
		m.folderBar != nil && m.folderBar.HasFolders(), m.chatListHidden)
}

// ChatListHidden reports whether the full-width chat layout is active.
func (m RootModel) ChatListHidden() bool { return m.chatListHidden }

// applyPaneLayout sizes the panes from the model's current layout and returns
// the command that retransmits inline images when their cell width changed.
func (m RootModel) applyPaneLayout() (RootModel, tea.Cmd) {
	if m.width <= 0 || m.height <= 0 {
		return m, nil
	}
	lay := m.layout()
	if lay.hasFolders {
		m.folderBar.SetSize(lay.folders.Width, lay.folders.Height)
	}
	if !m.chatListHidden {
		m.chatList.SetSize(lay.chatList.Width, lay.chatList.Height)
		if m.forum != nil {
			m.forum.SetSize(lay.chatList.Width, lay.chatList.Height)
			m.syncTopicListWindow()
		}
		m.syncChatListWindow()
	}
	m.chat.SetSize(lay.messages.Width, lay.messages.Height+lay.composer.Height)
	return m, m.retransmitOnColsChange()
}

// ensureChatListVisible leaves zen mode, laying the panes out again.
func (m RootModel) ensureChatListVisible() (RootModel, tea.Cmd) {
	if !m.chatListHidden {
		return m, nil
	}
	m.chatListHidden = false
	m.statusBar.SetChatListHidden(false)
	return m.applyPaneLayout()
}

// toggleChatList enters or leaves the full-width chat layout. Entering moves
// focus into the chat when it was in the pane being hidden; leaving with no
// chat open puts focus back on the chat list.
func (m RootModel) toggleChatList() (tea.Model, tea.Cmd) {
	m.chatListHidden = !m.chatListHidden
	var focusCmd tea.Cmd
	if m.chatListHidden {
		if m.focus != FocusChat {
			next, cmd := m.focusPane(FocusChat)
			m = next.(RootModel)
			focusCmd = cmd
		}
	} else if m.currentChatID == 0 && m.focus != FocusChatList {
		next, cmd := m.focusPane(FocusChatList)
		m = next.(RootModel)
		focusCmd = cmd
	}
	m.statusBar.SetChatListHidden(m.chatListHidden)
	m, layoutCmd := m.applyPaneLayout()
	return m, tea.Batch(focusCmd, layoutCmd)
}
