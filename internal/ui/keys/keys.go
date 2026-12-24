package keys

type Context string

const (
	ContextGlobal        Context = "global"
	ContextFolders       Context = "folders"
	ContextChatList      Context = "chatlist"
	ContextChat          Context = "chat"
	ContextComposer      Context = "composer"
	ContextSearch        Context = "search"
	ContextContextMenu   Context = "context_menu"
	ContextDeleteSubMenu Context = "delete_submenu"
	ContextChatMenu      Context = "chat_menu"
	ContextFolderSubMenu Context = "folder_submenu"
	ContextFilePicker    Context = "filepicker"
	ContextProfile       Context = "profile"
)

const (
	ActionFocusChatList  Action = "focus_chatlist"
	ActionFocusChat      Action = "focus_chat"
	ActionFocusFolders   Action = "focus_folders"
	ActionFocusPrev      Action = "focus_prev"
	ActionFocusNext      Action = "focus_next"
	ActionFolderPrev     Action = "folder_prev"
	ActionFolderNext     Action = "folder_next"
	ActionFolder1        Action = "folder_1"
	ActionFolder2        Action = "folder_2"
	ActionFolder3        Action = "folder_3"
	ActionFolder4        Action = "folder_4"
	ActionFolder5        Action = "folder_5"
	ActionFolder6        Action = "folder_6"
	ActionFolder7        Action = "folder_7"
	ActionFolder8        Action = "folder_8"
	ActionFolder9        Action = "folder_9"
	ActionChatPrev       Action = "chat_prev"
	ActionChatNext       Action = "chat_next"
	ActionToggleChatList Action = "toggle_chat_list"
	ActionQuit           Action = "quit"
	ActionDismissToast   Action = "dismiss_toast"
	ActionShowHelp       Action = "show_help"
	// ActionCommandPalette opens the searchable command palette.
	ActionCommandPalette Action = "command_palette"
	// ActionShowSettings opens the settings overlay: everything tele can be
	// configured with, in the order the config file has it.
	ActionShowSettings Action = "show_settings"
	// ActionLogOut logs out of the account, after a confirmation that names
	// what goes with it (#297). A chord, so it is not pressed by accident.
	ActionLogOut Action = "log_out"
	// ActionReloadConfig re-reads the config file and the theme files and
	// applies both. It ships with no default binding: it exists for the minutes
	// someone spends writing a theme or editing the config in another window,
	// and does not deserve a key the rest of the time. Bind it from the config
	// when you need it.
	ActionReloadConfig Action = "reload_config"
	// ActionReloadThemes is what this action used to be called, when it read
	// only the theme files. It does the same thing as ActionReloadConfig and is
	// kept because people have it bound in their configs; a rename is not a
	// reason to take somebody's key away.
	ActionReloadThemes Action = "reload_themes"
)

// ActionMsg wraps an Action as a bubbletea message.
type ActionMsg struct{ Action Action }

// KeyMap maps (context, key) → Action.
type KeyMap map[Context]map[string]Action

func DefaultKeyMap() KeyMap {
	return KeyMap{
		ContextGlobal: {
			"0":         ActionFocusFolders,
			"1":         ActionFocusChatList,
			"2":         ActionFocusChat,
			"alt+left":  ActionFolderPrev,
			"alt+right": ActionFolderNext,
			"alt+1":     ActionFolder1,
			"alt+2":     ActionFolder2,
			"alt+3":     ActionFolder3,
			"alt+4":     ActionFolder4,
			"alt+5":     ActionFolder5,
			"alt+6":     ActionFolder6,
			"alt+7":     ActionFolder7,
			"alt+8":     ActionFolder8,
			"alt+9":     ActionFolder9,
			"alt+up":    ActionChatPrev,
			"alt+down":  ActionChatNext,
			"z":         ActionToggleChatList,
			"ctrl+b":    ActionToggleChatList,
			"h":         ActionFocusPrev,
			"l":         ActionFocusNext,
			"left":      ActionFocusPrev,
			"right":     ActionFocusNext,
			"shift+tab": ActionFocusPrev,
			"tab":       ActionFocusNext,
			"ctrl+c":    ActionQuit,
			"ctrl+q":    ActionQuit,
			"q":         ActionQuit,
			"ctrl+x":    ActionDismissToast,
			"?":         ActionShowHelp,
			"f1":        ActionShowHelp,
			"ctrl+p":    ActionCommandPalette,
			",":         ActionShowSettings,
			"g L":       ActionLogOut,
			// The chat pane binds / to its own search, which wins there (#132).
			// alt+/ always opens chat search from any main pane.
			"/":     ActionChatSearch,
			"alt+/": ActionChatSearch,
			"g /":   ActionMessageSearchAll,
		},
		ContextFolders: {
			"j":      ActionDown,
			"k":      ActionUp,
			"down":   ActionDown,
			"up":     ActionUp,
			"home":   ActionGoTop,
			"end":    ActionGoBottom,
			"G":      ActionGoBottom,
			"g g":    ActionGoTop,
			"pgdown": ActionScrollHalfDown,
			"pgup":   ActionScrollHalfUp,
			"ctrl+d": ActionScrollHalfDown,
			"ctrl+u": ActionScrollHalfUp,
			"enter":  ActionConfirm,
		},
		ContextChatList: {
			"j":      ActionDown,
			"k":      ActionUp,
			"down":   ActionDown,
			"up":     ActionUp,
			"home":   ActionGoTop,
			"end":    ActionGoBottom,
			"G":      ActionGoBottom,
			"g g":    ActionGoTop,
			"pgdown": ActionScrollHalfDown,
			"pgup":   ActionScrollHalfUp,
			"ctrl+d": ActionScrollHalfDown,
			"ctrl+u": ActionScrollHalfUp,
			"enter":  ActionConfirm,
			"space":  ActionOpenContextMenu,
			"P":      ActionShowProfile,
			"esc":    ActionCancel,
		},
		// ContextChat is the live source for chat-pane keys, resolved through
		// the Matcher. "g g" is a chord (space-separated key tokens).
		ContextChat: {
			"j":      ActionCursorDown,
			"k":      ActionCursorUp,
			"down":   ActionCursorDown,
			"up":     ActionCursorUp,
			"home":   ActionGoTop,
			"end":    ActionGoBottom,
			"G":      ActionGoBottom,
			"g g":    ActionGoTop,
			"pgdown": ActionScrollHalfDown,
			"pgup":   ActionScrollHalfUp,
			"ctrl+d": ActionScrollHalfDown,
			"ctrl+u": ActionScrollHalfUp,
			"ctrl+j": ActionDown,
			"ctrl+k": ActionUp,
			"i":      ActionInsert,
			"a":      ActionInsert,
			"esc":    ActionNormal,
			"enter":  ActionConfirm,
			"/":      ActionMessageSearch,
			"space":  ActionOpenContextMenu,
			"r":      ActionReply,
			"e":      ActionEdit,
			"t":      ActionReact,
			"o":      ActionOpenInViewer,
			"O":      ActionOpenExternal,
			"p":      ActionPlayVoice,
			"f":      ActionForward,
			"u":      ActionAttach,
			"x":      ActionCancelUpload,
			"s":      ActionDownloadFile,
			"y":      ActionCopyMessage,
			"Y":      ActionCopyWithNames,
			"V":      ActionVisualSelect,
			"m":      ActionVisualMark,
			"P":      ActionShowProfile,
		},
		ContextComposer: {
			"enter":  ActionConfirm,
			"esc":    ActionNormal,
			"ctrl+t": ActionToggleSendAs,
			"ctrl+v": ActionPasteImage,
		},
		ContextContextMenu: {
			"j":     ActionDown,
			"down":  ActionDown,
			"k":     ActionUp,
			"up":    ActionUp,
			"enter": ActionConfirm,
			"space": ActionCancel,
			"esc":   ActionCancel,
			"r":     ActionReply,
			"t":     ActionReact,
			"e":     ActionEdit,
			"f":     ActionForward,
			"d":     ActionDelete,
			"g":     ActionJumpToOriginal,
			"o":     ActionOpenInViewer,
			"O":     ActionOpenExternal,
			"p":     ActionPlayVoice,
			"s":     ActionDownloadFile,
			"y":     ActionCopyMessage,
			"Y":     ActionCopyWithNames,
			"P":     ActionShowProfile,
		},
		ContextDeleteSubMenu: {
			"j":     ActionDown,
			"down":  ActionDown,
			"k":     ActionUp,
			"up":    ActionUp,
			"enter": ActionConfirm,
			"esc":   ActionCancel,
			"a":     ActionDeleteRevoke,
			"m":     ActionDeleteMe,
		},
		ContextChatMenu: {
			"j":     ActionDown,
			"down":  ActionDown,
			"k":     ActionUp,
			"up":    ActionUp,
			"enter": ActionConfirm,
			"space": ActionCancel,
			"esc":   ActionCancel,
			"r":     ActionMarkRead,
			"u":     ActionMarkUnread,
			"m":     ActionMute,
			"f":     ActionAddToFolder,
			"a":     ActionArchive,
			"P":     ActionShowProfile,
		},
		ContextFolderSubMenu: {
			"j":     ActionDown,
			"down":  ActionDown,
			"k":     ActionUp,
			"up":    ActionUp,
			"enter": ActionConfirm,
			"esc":   ActionCancel,
		},
		ContextSearch: {
			"esc":    ActionCancel,
			"enter":  ActionConfirm,
			"down":   ActionDown,
			"ctrl+j": ActionDown,
			"up":     ActionUp,
			"ctrl+k": ActionUp,
			"pgdown": ActionScrollHalfDown,
			"pgup":   ActionScrollHalfUp,
			"home":   ActionGoTop,
			"end":    ActionGoBottom,
			"tab":    ActionToggleScope,
		},
		// ContextProfile is the profile overlay's own context. It borrows the
		// menus' letters where the action is the same one: m mutes, y copies.
		//
		// There is nothing to move through and nothing to confirm: the overlay
		// names its actions on its bottom border and each one is its own key, so
		// j/k and enter are absent rather than bound to nothing (#236).
		ContextProfile: {
			"space": ActionCancel,
			"esc":   ActionCancel,
			"o":     ActionOpenChat,
			"m":     ActionMute,
			"y":     ActionCopyUsername,
		},
		ContextFilePicker: {
			"esc":    ActionCancel,
			"enter":  ActionConfirm,
			"down":   ActionDown,
			"ctrl+j": ActionDown,
			"j":      ActionDown,
			"up":     ActionUp,
			"ctrl+k": ActionUp,
			"k":      ActionUp,
		},
	}
}
