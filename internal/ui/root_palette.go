package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/components"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
)

// paletteCommand is one entry in the command palette: what the component
// shows, and how the root model carries it out.
type paletteCommand struct {
	id       string
	title    string
	category string
	hint     string
	keywords string
	run      func(RootModel) (RootModel, tea.Cmd)
}

func (m RootModel) keyHint(ctx keys.Context, action keys.Action) string {
	k := m.keyMap.KeyFor(ctx, action)
	if k == "" {
		return ""
	}
	return components.DisplayKey(k)
}

func (m RootModel) runGlobalAction(action keys.Action) func(RootModel) (RootModel, tea.Cmd) {
	return func(cur RootModel) (RootModel, tea.Cmd) {
		next, cmd, _ := cur.globalAction(action)
		if rm, ok := next.(RootModel); ok {
			return rm, cmd
		}
		return cur, cmd
	}
}

// openCommandPalette builds the context-aware command list and opens it.
func (m RootModel) openCommandPalette() (RootModel, tea.Cmd) {
	if asks, ok := m.settingsStore.(interface{ Refresh() }); ok {
		asks.Refresh()
		m.syncNinjaStatus()
	}
	cmds := m.paletteCommands()
	items := make([]components.CommandItem, 0, len(cmds))
	for _, c := range cmds {
		items = append(items, components.CommandItem{
			ID:       c.id,
			Title:    c.title,
			Category: c.category,
			Hint:     c.hint,
			Keywords: c.keywords,
		})
	}
	items = m.rankPaletteItems(items)
	m.palette = components.NewCommandPalette(items, m.width, m.height)
	m.mentionPopup = nil
	return m, nil
}

const maxPaletteRecent = 5

func (m *RootModel) recordPaletteUse(id string) {
	if id == "" {
		return
	}
	if m.paletteUsage == nil {
		m.paletteUsage = make(map[string]int)
	}
	m.paletteUsage[id]++
	next := make([]string, 0, maxPaletteRecent)
	next = append(next, id)
	for _, prev := range m.paletteRecent {
		if prev == id {
			continue
		}
		next = append(next, prev)
		if len(next) >= maxPaletteRecent {
			break
		}
	}
	m.paletteRecent = next
}

// rankPaletteItems lifts recently used commands to the top (most recent first)
// and labels them "Recent" so frequent actions are immediately accessible.
func (m RootModel) rankPaletteItems(items []components.CommandItem) []components.CommandItem {
	if len(m.paletteRecent) == 0 {
		return items
	}
	byID := make(map[string]components.CommandItem, len(items))
	for _, it := range items {
		byID[it.ID] = it
	}
	out := make([]components.CommandItem, 0, len(items))
	promoted := make(map[string]bool, len(m.paletteRecent))
	for _, id := range m.paletteRecent {
		it, ok := byID[id]
		if !ok {
			continue
		}
		it.Category = "Recent"
		out = append(out, it)
		promoted[id] = true
	}
	for _, it := range items {
		if promoted[it.ID] {
			continue
		}
		out = append(out, it)
	}
	return out
}

// runPaletteCommand finds the command by ID in the current context and runs
// it. The palette is already closed when this is called.
func (m RootModel) runPaletteCommand(id string) (RootModel, tea.Cmd) {
	for _, c := range m.paletteCommands() {
		if c.id == id {
			m.recordPaletteUse(id)
			return c.run(m)
		}
	}
	return m, nil
}

// paletteChatTarget describes the row the chat-list cursor sits on: a chat,
// or a topic while a forum's topic list fills the middle pane.
func (m RootModel) paletteChatTarget() (chatID int64, topicID int, unread int, muted, archived, ok bool) {
	if m.forum != nil {
		row, ok := m.forum.CursorTopic()
		if !ok {
			return 0, 0, 0, false, false, false
		}
		return m.forum.ChatID(), row.ID, row.Unread, row.Muted, false, true
	}
	row, ok := m.chatList.CursorChat()
	if !ok {
		return 0, 0, 0, false, false, false
	}
	return row.ID, 0, row.Unread, row.Muted, row.Archived, true
}

func (m RootModel) paletteCommands() []paletteCommand {
	cmds := make([]paletteCommand, 0, 36)
	globals := make([]paletteCommand, 0, 16)
	add := func(c paletteCommand) { cmds = append(cmds, c) }
	global := func(id, title, category, keywords string, ctx keys.Context, action keys.Action) {
		globals = append(globals, paletteCommand{
			id:       id,
			title:    title,
			category: category,
			hint:     m.keyHint(ctx, action),
			keywords: keywords,
			run:      m.runGlobalAction(action),
		})
	}

	// Global actions, always available.
	chatSearchHint := m.keyHint(keys.ContextGlobal, keys.ActionChatSearch)
	if m.focus == FocusChat && m.keyMap.Resolve(keys.ContextGlobal, "alt+/") == keys.ActionChatSearch {
		chatSearchHint = components.DisplayKey("alt+/")
	}
	globals = append(globals, paletteCommand{
		id:       "search.chats",
		title:    "Search chats",
		category: "Search",
		hint:     chatSearchHint,
		keywords: "find open dialog chats найти поиск чат диалог",
		run:      m.runGlobalAction(keys.ActionChatSearch),
	})
	if m.currentChatID != 0 {
		global("search.messages.chat", "Search messages in this chat", "Search",
			"find message history current chat найти поиск сообщения история чат", keys.ContextChat, keys.ActionMessageSearch)
	}
	global("search.messages.all", "Search messages in all chats", "Search",
		"find message history everywhere global найти поиск сообщения везде все чаты", keys.ContextGlobal, keys.ActionMessageSearchAll)
	if m.folderBar != nil && m.folderBar.HasFolders() {
		global("focus.folders", "Focus folders", "View", "pane sidebar filters папки фокус", keys.ContextGlobal, keys.ActionFocusFolders)
		for i, f := range m.folderBar.Folders() {
			folder := f
			hint := ""
			if act := folderSlotAction(i); act != keys.ActionNone {
				hint = m.keyHint(keys.ContextGlobal, act)
			}
			keywords := "folder switch filter папка открыть перейти " + folder.Title
			if folder.ID == 0 {
				keywords += " all chats все чаты"
			} else if folder.ID == domainArchiveFolderID {
				keywords += " archive архив"
			}
			globals = append(globals, paletteCommand{
				id:       fmt.Sprintf("folder.open.%d", folder.ID),
				title:    "Folder: " + folder.Title,
				category: "Folders",
				hint:     hint,
				keywords: keywords,
				run: func(cur RootModel) (RootModel, tea.Cmd) {
					return cur.switchToFolderID(folder.ID)
				},
			})
		}
	}
	global("focus.chatlist", "Focus chat list", "View", "pane chats sidebar чаты список фокус", keys.ContextGlobal, keys.ActionFocusChatList)
	global("focus.chat", "Focus chat", "View", "pane messages conversation чат сообщения фокус", keys.ContextGlobal, keys.ActionFocusChat)
	global("view.zen", "Toggle chat list (zen mode)", "View",
		"hide show sidebar full width focus скрыть показать список чатов зен режим полный экран", keys.ContextGlobal, keys.ActionToggleChatList)
	if m.settingsStore != nil {
		on := m.ninjaMode()
		title := "Enable ninja mode"
		if on {
			title = "Disable ninja mode"
		}
		globals = append(globals, paletteCommand{
			id:       "privacy.ninja",
			title:    title,
			category: "Privacy",
			keywords: "ninja ghost invisible offline privacy status read typing ниндзя невидимка призрак оффлайн скрыть онлайн статус",
			run: func(cur RootModel) (RootModel, tea.Cmd) {
				next := !cur.ninjaMode()
				if err := cur.settingsStore.Set("privacy.ninja_mode", next); err != nil {
					return cur, cur.retiringToast(components.ToastError, "ninja mode: "+err.Error())
				}
				cur.syncNinjaStatus()
				if next {
					cur.statusBar.SetStatus("Ninja mode on")
				} else {
					cur.statusBar.SetStatus("Ninja mode off")
				}
				return cur, nil
			},
		})
		focusOn := m.focusMode()
		focusTitle := "Enable focus mode (hide channels & bots)"
		if focusOn {
			focusTitle = "Disable focus mode (show channels & bots)"
		}
		globals = append(globals, paletteCommand{
			id:       "view.focus",
			title:    focusTitle,
			category: "View",
			keywords: "focus mode doomscroll hide channels bots people groups фокус каналы боты люди скрыть думскроллинг",
			run: func(cur RootModel) (RootModel, tea.Cmd) {
				next := !cur.focusMode()
				if err := cur.settingsStore.Set("ui.focus_mode", next); err != nil {
					return cur, cur.retiringToast(components.ToastError, "focus mode: "+err.Error())
				}
				cur.chatList.ResetPosition()
				cur.syncNinjaStatus()
				if next {
					cur.statusBar.SetStatus("Focus mode on — channels & bots hidden in All Chats")
				} else {
					cur.statusBar.SetStatus("Focus mode off — showing all chats")
				}
				return cur, nil
			},
		})
		quietOn := m.quietBadges()
		quietTitle := "Enable quiet badges (dots on channels & muted)"
		if quietOn {
			quietTitle = "Disable quiet badges (show counts)"
		}
		globals = append(globals, paletteCommand{
			id:       "view.quiet_badges",
			title:    quietTitle,
			category: "View",
			keywords: "quiet badges unread dots mute channels counts тихие счётчики точки каналы замьюченные",
			run: func(cur RootModel) (RootModel, tea.Cmd) {
				next := !cur.quietBadges()
				if err := cur.settingsStore.Set("ui.quiet_badges", next); err != nil {
					return cur, cur.retiringToast(components.ToastError, "quiet badges: "+err.Error())
				}
				cur.syncNinjaStatus()
				if next {
					cur.statusBar.SetStatus("Quiet badges on")
				} else {
					cur.statusBar.SetStatus("Quiet badges off")
				}
				return cur, nil
			},
		})
	}
	global("app.settings", "Settings", "App", "preferences config options настройки конфиг параметры", keys.ContextGlobal, keys.ActionShowSettings)
	if m.currentChatID != 0 {
		add(paletteCommand{
			id:       "sticker.open",
			title:    "Stickers: Open picker",
			category: "Chat",
			keywords: "sticker emoji pack send стикер стикеры пак отправить",
			run: func(cur RootModel) (RootModel, tea.Cmd) {
				cmd := cur.openStickerPicker()
				return cur, cmd
			},
		})
	}
	global("app.help", "Keyboard shortcuts", "App", "help keybindings keys помощь подсказки клавиши шорткаты", keys.ContextGlobal, keys.ActionShowHelp)
	global("app.reload", "Reload config and theme", "App",
		"refresh reread colors theme config перезагрузить обновить конфиг тему цвета", keys.ContextGlobal, keys.ActionReloadConfig)
	global("app.logout", "Log out", "App", "sign out account выйти разлогиниться аккаунт", keys.ContextGlobal, keys.ActionLogOut)
	global("app.quit", "Quit tele", "App", "exit close выход закрыть выйти завершить", keys.ContextGlobal, keys.ActionQuit)

	// Chat-list actions act on the row under the cursor.
	if m.focus == FocusChatList {
		chatID, topicID, _, muted, archived, ok := m.paletteChatTarget()
		if ok {
			openTitle := "Open selected chat"
			openKeywords := "enter select conversation dialog открыть выбранный чат"
			if m.forum != nil {
				openTitle = "Open selected topic"
				openKeywords = "enter select conversation forum thread открыть тему"
			}
			add(paletteCommand{
				id: "chatlist.open", title: openTitle, category: "Chats",
				hint: m.keyHint(keys.ContextChatList, keys.ActionConfirm), keywords: openKeywords,
				run: func(cur RootModel) (RootModel, tea.Cmd) {
					if cur.forum != nil {
						pane, cmd := cur.forum.Update(keys.ActionMsg{Action: keys.ActionConfirm})
						cur.forum = pane.(*screens.TopicListModel)
						cur.syncTopicListWindow()
						return cur, cmd
					}
					pane, cmd := cur.chatList.Update(keys.ActionMsg{Action: keys.ActionConfirm})
					cur.chatList = pane.(*screens.ChatListModel)
					cur.syncChatListWindow()
					return cur, cmd
				},
			})
			menuTitle := "Chat actions menu"
			if m.forum != nil {
				menuTitle = "Topic actions menu"
			}
			add(paletteCommand{
				id: "chatlist.menu", title: menuTitle, category: "Chats",
				hint:     m.keyHint(keys.ContextChatList, keys.ActionOpenContextMenu),
				keywords: "context menu actions mute archive folder меню действия чата",
				run: func(cur RootModel) (RootModel, tea.Cmd) {
					if cur.forum != nil {
						return cur.openTopicMenu()
					}
					return cur.openChatMenu()
				},
			})
			profileTitle := "Show chat profile"
			profileKeywords := "person user info about contact профиль пользователь инфо контакт"
			if m.forum != nil {
				profileTitle = "Show topic profile"
				profileKeywords = "person user info forum профиль тема"
			}
			if m.profileTargetUserID() != 0 {
				add(paletteCommand{
					id: "chatlist.profile", title: profileTitle, category: "Chats",
					hint:     m.keyHint(keys.ContextChatList, keys.ActionShowProfile),
					keywords: profileKeywords,
					run: func(cur RootModel) (RootModel, tea.Cmd) {
						return cur.openProfile(cur.profileTargetUserID())
					},
				})
			}
			chatReq := func(id string, title, keywords string, req func() tea.Msg) {
				add(paletteCommand{
					id: id, title: title, category: "Chats", keywords: keywords,
					run: func(cur RootModel) (RootModel, tea.Cmd) {
						next, cmd, _ := cur.handleChatMenuRequest(req())
						return next, cmd
					},
				})
			}
			chatReq("chatlist.read", "Mark as read", "unread clear badge seen прочитано отметить",
				func() tea.Msg {
					return components.ToggleUnreadRequest{ChatID: chatID, TopicID: topicID, Unread: false}
				})
			if m.forum == nil {
				chatReq("chatlist.unread", "Mark as unread", "read unread mark badge непрочитано",
					func() tea.Msg {
						return components.ToggleUnreadRequest{ChatID: chatID, TopicID: topicID, Unread: true}
					})
			}
			if muted {
				chatReq("chatlist.mute", "Unmute chat", "sound notifications quiet включить звук разглушить",
					func() tea.Msg {
						return components.ToggleMuteRequest{ChatID: chatID, TopicID: topicID, Muted: false}
					})
			} else {
				chatReq("chatlist.mute", "Mute chat", "sound notifications quiet silence заглушить звук уведомления",
					func() tea.Msg {
						return components.ToggleMuteRequest{ChatID: chatID, TopicID: topicID, Muted: true}
					})
			}
			if m.forum == nil {
				if archived {
					chatReq("chatlist.archive", "Unarchive chat", "archive restore inbox разархивировать вернуть",
						func() tea.Msg {
							return components.ToggleArchiveRequest{ChatID: chatID, Archived: false}
						})
				} else {
					chatReq("chatlist.archive", "Archive chat", "archive hide inbox архив архивировать",
						func() tea.Msg {
							return components.ToggleArchiveRequest{ChatID: chatID, Archived: true}
						})
				}
			}
		}
	}

	// Chat-pane actions act on the open chat and its selected message.
	if m.focus == FocusChat && m.currentChatID != 0 {
		add(paletteCommand{
			id: "chat.write", title: "Write a message", category: "Chat",
			hint:     m.keyHint(keys.ContextChat, keys.ActionInsert),
			keywords: "compose type send reply new message input написать сообщение печатать ввод отправить",
			run: func(cur RootModel) (RootModel, tea.Cmd) {
				cur.vimState.Mode = keys.ModeInsert
				cur.statusBar.SetMode(keys.ModeInsert)
				if cur.chat != nil {
					pane, cmd := cur.chat.Update(keys.ActionMsg{Action: keys.ActionInsert})
					cur.chat = pane.(*screens.ChatModel)
					return cur, cmd
				}
				return cur, nil
			},
		})
		add(paletteCommand{
			id: "chat.attach", title: "Attach file", category: "Chat",
			hint:     m.keyHint(keys.ContextChat, keys.ActionAttach),
			keywords: "upload send photo video document media file прикрепить файл загрузить фото видео документ",
			run: func(cur RootModel) (RootModel, tea.Cmd) {
				return cur.openFilePicker()
			},
		})
		if len(m.pendingAttachments) > 0 || (m.chat != nil && (m.chat.ReplyToMsgID() != 0 || m.chat.EditMsgID() != 0)) {
			add(paletteCommand{
				id: "chat.cancel", title: "Cancel reply, edit or attachment", category: "Chat",
				hint:     m.keyHint(keys.ContextChat, keys.ActionCancelUpload),
				keywords: "drop discard remove attachment reply edit отменить ответ редактирование вложение",
				run: func(cur RootModel) (RootModel, tea.Cmd) {
					return cur.handleCancelUpload()
				},
			})
		}
		if m.profileTargetUserID() != 0 {
			add(paletteCommand{
				id: "chat.profile", title: "Show profile", category: "Chat",
				hint:     m.keyHint(keys.ContextChat, keys.ActionShowProfile),
				keywords: "person user info about contact author профиль пользователь инфо автор",
				run: func(cur RootModel) (RootModel, tea.Cmd) {
					return cur.openProfile(cur.profileTargetUserID())
				},
			})
		}
		chatID, topicID := m.currentChatID, m.currentTopicID
		add(paletteCommand{
			id: "chat.read", title: "Mark chat as read", category: "Chat",
			keywords: "unread clear badge seen прочитано отметить чат",
			run: func(cur RootModel) (RootModel, tea.Cmd) {
				next, cmd, _ := cur.handleChatMenuRequest(components.ToggleUnreadRequest{
					ChatID: chatID, TopicID: topicID, Unread: false,
				})
				return next, cmd
			},
		})

		if m.chat != nil {
			if entry, ok := m.chat.SelectedOutboxEntry(); ok {
				ref := entry.Ref
				if entry.State == domain.OutboxFailed {
					add(paletteCommand{
						id: "outbox.retry", title: "Retry failed send", category: "Message",
						keywords: "resend queued outbox failed повторить отправить очередь",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							return cur.handleRetryOutbox(components.RetryOutboxRequest{Ref: ref})
						},
					})
				}
				add(paletteCommand{
					id: "outbox.discard", title: "Discard queued send", category: "Message",
					keywords: "delete cancel queued outbox удалить отменить очередь",
					run: func(cur RootModel) (RootModel, tea.Cmd) {
						return cur.handleDiscardOutbox(components.DiscardOutboxRequest{Ref: ref})
					},
				})
			}
			if msgID := m.chat.SelectedMessageID(); msgID != 0 {
				isService := m.chat.SelectedMessageIsService()
				isOut := m.chat.SelectedMessageIsOut()
				if !isService {
					add(paletteCommand{
						id: "msg.reply", title: "Reply to message", category: "Message",
						hint:     m.keyHint(keys.ContextChat, keys.ActionReply),
						keywords: "answer quote respond message ответить ответ цитата сообщение",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							return cur, cur.activateReply(msgID)
						},
					})
				}
				if !isService && isOut {
					add(paletteCommand{
						id: "msg.edit", title: "Edit message", category: "Message",
						hint:     m.keyHint(keys.ContextChat, keys.ActionEdit),
						keywords: "change modify fix own message text редактировать изменить исправить свое сообщение",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							return cur, cur.activateEdit(msgID)
						},
					})
				}
				if !isService {
					add(paletteCommand{
						id: "msg.react", title: "React to message", category: "Message",
						hint:     m.keyHint(keys.ContextChat, keys.ActionReact),
						keywords: "emoji reaction like реакция эмодзи лайк",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							return cur.openReactionPicker(msgID), nil
						},
					})
					add(paletteCommand{
						id: "msg.forward", title: "Forward message", category: "Message",
						hint:     m.keyHint(keys.ContextChat, keys.ActionForward),
						keywords: "share send to chat переслать поделиться отправить",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							return cur.openForwardPicker(msgID)
						},
					})
				}
				if text, ok := m.chat.SelectedMessageText(); ok {
					add(paletteCommand{
						id: "msg.copy", title: "Copy message text", category: "Message",
						hint:     m.keyHint(keys.ContextChat, keys.ActionCopyMessage),
						keywords: "clipboard text copy копировать текст буфер",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							return cur, copyToClipboardCmd(text)
						},
					})
				}
				if _, video := m.chat.SelectedMessageVideo(); video || m.chat.SelectedMessagePhotoID() != 0 {
					add(paletteCommand{
						id: "msg.external", title: "Open in system viewer", category: "Message",
						hint:     m.keyHint(keys.ContextChat, keys.ActionOpenExternal),
						keywords: "external photo video открыть фото видео системный просмотрщик плеер",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							if id := cur.chat.SelectedMessagePhotoID(); id != 0 {
								return cur.openPhotoExternal(id)
							}
							return cur.startDocumentOpen(cur.chat.SelectedMessageID(), cur.selectedDownloadLabel())
						},
					})
				}
				if len(m.chat.SelectedMessageOpenTargets()) > 0 {
					add(paletteCommand{
						id: "msg.open", title: "Open media or link", category: "Message",
						hint:     m.keyHint(keys.ContextChat, keys.ActionOpenInViewer),
						keywords: "view photo video link browser viewer открыть медиа ссылка фото видео просмотр",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							next, cmd := cur.handleOpen()
							if rm, ok := next.(RootModel); ok {
								return rm, cmd
							}
							return cur, cmd
						},
					})
				}
				if _, _, ok := m.chat.SelectedMessageDownloadDoc(); ok {
					add(paletteCommand{
						id: "msg.download", title: "Download file", category: "Message",
						hint:     m.keyHint(keys.ContextChat, keys.ActionDownloadFile),
						keywords: "save attachment media photo video скачать сохранить файл вложение",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							return cur.handleDownloadSelected()
						},
					})
				}
				if _, ok := m.chat.SelectedMessageVoice(); ok {
					add(paletteCommand{
						id: "msg.voice", title: "Play voice message", category: "Message",
						hint:     m.keyHint(keys.ContextChat, keys.ActionPlayVoice),
						keywords: "audio listen voice note голосовое аудио воспроизвести послушать",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							return cur.handlePlayVoice()
						},
					})
				}
				if replyTo := m.chat.SelectedMessageReplyToMsgID(); replyTo != 0 {
					add(paletteCommand{
						id: "msg.jump", title: "Jump to original message", category: "Message",
						keywords: "reply parent source quoted jump перейти оригинал ответ источник",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							if cur.chat.ScrollToMessage(replyTo) {
								return cur.highlightJump(replyTo)
							}
							cur.jumpToMessage(replyTo)
							return cur, nil
						},
					})
				}
				add(paletteCommand{
					id: "msg.delete.me", title: "Delete message for me", category: "Message",
					keywords: "remove delete message удалить сообщение себе",
					run: func(cur RootModel) (RootModel, tea.Cmd) {
						cur.pendingDelete = components.DeleteMsgRequest{MsgID: msgID, Revoke: false}
						cur.confirmDelete = components.NewConfirmModalWithLabels(
							"Delete", "Delete this message for you?", "delete", cur.width, cur.height,
						)
						return cur, nil
					},
				})
				if isOut && !isService {
					add(paletteCommand{
						id: "msg.delete.everyone", title: "Delete message for everyone", category: "Message",
						keywords: "remove revoke delete message удалить сообщение всем отозвать",
						run: func(cur RootModel) (RootModel, tea.Cmd) {
							cur.pendingDelete = components.DeleteMsgRequest{MsgID: msgID, Revoke: true}
							cur.confirmDelete = components.NewConfirmModalWithLabels(
								"Delete", "Delete this message for everyone?", "delete", cur.width, cur.height,
							)
							return cur, nil
						},
					})
				}
			}
		}
	}
	// Context actions come first so the focused pane's commands are the first
	// rows and win ties when a short query matches several titles.
	return append(cmds, globals...)
}
