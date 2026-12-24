package ui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/sorokin-vladimir/tele/internal/core/project"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
)

// domainArchiveFolderID is the Archive virtual folder, named here so the folder
// handling reads without a domain import at every use.
const domainArchiveFolderID = domain.ArchiveFolderID

// folderSlotAction maps a 0-based screen slot (0..8) to its Alt+1..9 action.
func folderSlotAction(idx int) keys.Action {
	switch idx {
	case 0:
		return keys.ActionFolder1
	case 1:
		return keys.ActionFolder2
	case 2:
		return keys.ActionFolder3
	case 3:
		return keys.ActionFolder4
	case 4:
		return keys.ActionFolder5
	case 5:
		return keys.ActionFolder6
	case 6:
		return keys.ActionFolder7
	case 7:
		return keys.ActionFolder8
	case 8:
		return keys.ActionFolder9
	default:
		return keys.ActionNone
	}
}

// folderActionIndex maps an ActionFolder1..ActionFolder9 to its 0-based slot.
func folderActionIndex(action keys.Action) (int, bool) {
	switch action {
	case keys.ActionFolder1:
		return 0, true
	case keys.ActionFolder2:
		return 1, true
	case keys.ActionFolder3:
		return 2, true
	case keys.ActionFolder4:
		return 3, true
	case keys.ActionFolder5:
		return 4, true
	case keys.ActionFolder6:
		return 5, true
	case keys.ActionFolder7:
		return 6, true
	case keys.ActionFolder8:
		return 7, true
	case keys.ActionFolder9:
		return 8, true
	default:
		return 0, false
	}
}

// selectFolder re-points the chatlist window at another folder. Filtering and
// ordering are the core's: the client only says which folder it is looking at.
// Switching to a different folder resets the list position to the top so a
// deep scroll in one folder never drops the next folder in the middle.
func (m RootModel) selectFolder(id int) (RootModel, tea.Cmd) {
	if id != m.activeFolder {
		m.chatList.ResetPosition()
	}
	m.activeFolder = id
	if m.owner != nil && m.chatListSub != 0 {
		offset, limit, _ := m.chatList.WindowRequest()
		m.owner.MoveWindow(m.chatListSub, project.ChatListWindow{
			Folder:    id,
			Offset:    offset,
			Limit:     limit,
			HideNoise: m.focusMode(),
		})
	}
	return m, nil
}

// applyFolderSelection completes an explicit folder switch: unhides the chat
// list when in zen mode, leaves any open forum, selects the folder, and moves
// focus to the chat list.
func (m RootModel) applyFolderSelection(filter *domain.FolderFilter) (RootModel, tea.Cmd) {
	folder := 0
	if filter != nil {
		folder = filter.ID
	}
	var layoutCmd tea.Cmd
	m, layoutCmd = m.ensureChatListVisible()
	m = m.leaveForum()
	m, selCmd := m.selectFolder(folder)
	result, focusCmd := m.focusPane(FocusChatList)
	return result.(RootModel), tea.Batch(layoutCmd, selCmd, focusCmd)
}

func (m RootModel) switchToFolderIndex(idx int) (RootModel, tea.Cmd) {
	if m.folderBar == nil || !m.folderBar.HasFolders() {
		return m, nil
	}
	filter, ok := m.folderBar.SelectIndex(idx)
	if !ok {
		return m, nil
	}
	return m.applyFolderSelection(filter)
}

func (m RootModel) switchToFolderID(id int) (RootModel, tea.Cmd) {
	if m.folderBar == nil || !m.folderBar.HasFolders() {
		return m, nil
	}
	filter, ok := m.folderBar.SelectByID(id)
	if !ok {
		return m, nil
	}
	return m.applyFolderSelection(filter)
}

func (m RootModel) stepFolder(delta int) (RootModel, tea.Cmd) {
	if m.folderBar == nil || !m.folderBar.HasFolders() {
		return m, nil
	}
	filter, ok := m.folderBar.StepActive(delta)
	if !ok {
		return m, nil
	}
	return m.applyFolderSelection(filter)
}

// stepChat immediately opens the previous (delta=-1) or next (delta=+1) chat
// in the current list, or topic when viewing a forum's topic list.
func (m RootModel) stepChat(delta int) (RootModel, tea.Cmd) {
	if delta == 0 {
		return m, nil
	}
	if m.forum != nil {
		total := m.forum.Total()
		if total == 0 {
			return m, nil
		}
		target := m.forum.Cursor() + delta
		if m.focus != FocusChatList {
			if active := m.forum.ActiveIdx(); active >= 0 {
				target = active + delta
			} else if m.currentTopicID != 0 {
				target = m.forum.Cursor()
			}
		}
		if target < 0 || target >= total {
			return m, nil
		}
		m.forum.SetCursor(target)
		m.syncTopicListWindow()
		row, ok := m.forum.CursorTopic()
		if !ok {
			return m, nil
		}
		return m.openTopic(screens.OpenTopicMsg{
			ChatID:  m.forum.ChatID(),
			TopicID: row.ID,
			Title:   screens.TopicTitle(row),
		})
	}

	total := m.chatList.Total()
	if total == 0 {
		return m, nil
	}
	target := m.chatList.Cursor() + delta
	if m.focus != FocusChatList {
		if active := m.chatList.ActiveIdx(); active >= 0 {
			target = active + delta
		} else if m.currentChatID != 0 {
			target = m.chatList.Cursor()
		}
	}
	if target < 0 || target >= total {
		return m, nil
	}
	m.chatList.SetCursor(target)
	m.syncChatListWindow()
	row, ok := m.chatList.CursorChat()
	if !ok {
		return m, nil
	}
	return m.updateNetworkMsg(screens.OpenChatMsg{
		ChatID:  row.ID,
		Title:   row.Title,
		IsForum: row.IsForum,
	})
}
