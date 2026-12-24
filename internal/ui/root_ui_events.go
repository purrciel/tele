package ui

import (
	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/sorokin-vladimir/tele/internal/ui/components"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

// toastAnimTickMsg advances the toast slide animation by one frame.
type toastAnimTickMsg struct{}

// presenceTickMsg triggers a lightweight redraw so relative "last seen" labels
// stay fresh without waiting for input or network events.
type presenceTickMsg struct{}

// setDarkBackground records the terminal/OS theme by selecting the matching
// slot. Every color in the app comes from the current theme, so the selected
// slot is the whole of the state and this is the only place it changes
// (issue #148).
func (m *RootModel) setDarkBackground(isDark bool) {
	theme.Apply(isDark)
}

// updateUIMsg handles messages that update layout, navigation, overlays, and animations.
func (m RootModel) updateUIMsg(msg tea.Msg) (RootModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		m.setDarkBackground(msg.IsDark())
		return m, nil

	// Unsolicited OS color-scheme reports (DEC mode 2031) arrive as raw
	// ultraviolet events; flip the theme directly with no further command.
	case uv.DarkColorSchemeEvent:
		m.setDarkBackground(true)
		return m, nil
	case uv.LightColorSchemeEvent:
		m.setDarkBackground(false)
		return m, nil

	// Fallback for terminals without mode 2031: re-read the background color
	// when the window regains focus, so a theme change made while away is
	// reflected (issue #148).
	case tea.FocusMsg:
		return m, requestBGColorCmd()
	case tea.BlurMsg:
		return m, nil

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.logo.SetWidth(msg.Width)
		m.login.SetRoom(loginRoom(msg.Width, msg.Height))
		m.statusBar.SetWidth(msg.Width)
		m.toasts.SetSize(msg.Width, msg.Height)
		for _, w := range []*screens.MessageSearchModel{m.searchMemory.chat, m.searchMemory.all} {
			if w != nil {
				w.SetSize(msg.Width, msg.Height)
			}
		}
		var layoutCmd tea.Cmd
		m, layoutCmd = m.applyPaneLayout()
		// An open profile re-wraps its bio to the new width instead of stamping
		// the one it opened at.
		var avatarCmd tea.Cmd
		if m.profile != nil {
			before, _ := m.profile.AvatarBox()
			m.profile.SetSize(msg.Width, msg.Height)
			// The avatar ladder answers to height as well as width, so the
			// picture can need re-sending after a resize that left the columns
			// alone and the retransmit below with nothing to do (#236).
			if after, _ := m.profile.AvatarBox(); after != before && m.profile.Avatar() != nil {
				avatarCmd = m.transmitAvatarCmd(m.profile.Avatar())
			}
		}
		if m.confirmQuit != nil {
			m.confirmQuit.SetSize(msg.Width, msg.Height)
		}
		if m.confirmDelete != nil {
			m.confirmDelete.SetSize(msg.Width, msg.Height)
		}
		if m.stickerPicker != nil {
			m.stickerPicker.SetSize(msg.Width, msg.Height)
		}
		if m.palette != nil {
			m.palette.SetSize(msg.Width, msg.Height)
		}
		return m, tea.Batch(avatarCmd, layoutCmd)

	case retransmitTickMsg:
		// Only the latest debounce tick performs the retransmit; earlier ones
		// were superseded by a newer width change. Request a reset so reconcile
		// deletes the stale-width placements and re-transmits at the new width.
		if msg.gen != m.retransmitGen {
			return m, nil
		}
		m.requestKittyReset()
		return m, nil

	case screens.FolderSelectedMsg:
		// Picking a folder, even the one already shown, is leaving the forum:
		// the person asked to see that folder's chats (#307). Not done in
		// selectFolder, whose automatic fallback from an emptied Archive must
		// not pull anyone out of the forum they are reading.
		return m.applyFolderSelection(msg.Filter)

	case screens.TransitionToMainMsg:
		m.screen = ScreenMain
		m.statusBar.SetVerbose(m.verbose)
		m.statusBar.SetActivePane("chatlist")
		// The chat list is a window onto the account, and this is the moment it
		// first has a size to ask for one.
		m.subscribeChatList()
		// The spinner loop is (re)started by ensureAnimationTicks when an actual
		// spinner is active (e.g. chats still loading); no unconditional start.
		return m, m.noticeAfterLoginCmd()

	case screens.CloseSearchMsg:
		m.searchModel = nil
		return m, nil

	case screens.SearchUsersResult:
		if m.searchModel != nil {
			newSearch, cmd := m.searchModel.Update(msg)
			m.searchModel = newSearch
			return m, cmd
		}
		return m, nil

	case components.JumpToMsgRequest:
		m.contextMenu = nil
		if m.chat.ScrollToMessage(msg.MsgID) {
			return m.highlightJump(msg.MsgID)
		}
		// Not in the window: move the window onto it. The owner fetches it
		// when the store does not hold it, and it is highlighted on arrival.
		m.jumpToMessage(msg.MsgID)
		return m, nil

	case msgHighlightFadeMsg:
		// Ignore ticks from a superseded highlight.
		if msg.serial != m.msgHighlightSerial {
			return m, nil
		}
		if m.chat.StepHighlight() {
			return m, msgHighlightFadeCmd(m.msgHighlightSerial)
		}
		return m, nil

	case chatHighlightFadeMsg:
		if msg.serial != m.chatHighlightSerial {
			return m, nil
		}
		if m.chatList.StepChatHighlight() {
			return m, chatHighlightFadeCmd(m.chatHighlightSerial)
		}
		return m, nil

	case components.ReplyMsgRequest:
		m.contextMenu = nil
		return m, m.activateReply(msg.MsgID)

	case components.ForwardMsgRequest:
		return m.openForwardPicker(msg.MsgID)

	case components.EditMsgRequest:
		m.contextMenu = nil
		return m, m.activateEdit(msg.MsgID)

	case components.CloseContextMenuMsg:
		m.contextMenu = nil
		m.chatMenu = nil
		return m, nil

	case components.ToggleMuteRequest, components.ToggleUnreadRequest,
		components.AddToFolderRequest, components.ToggleArchiveRequest:
		if rm, cmd, ok := m.handleChatMenuRequest(msg); ok {
			return rm, cmd
		}
		return m, nil

	case components.ReactMsgRequest:
		return m.openReactionPicker(msg.MsgID), nil

	case components.CloseReactionPickerMsg:
		m.reactionPicker = nil
		return m, nil

	case components.LogoTickMsg:
		m.logo.Tick()
		m.chat.TickLogo()
		if m.logoShouldTick() {
			return m, logoTickCmd()
		}
		m.logoTicking = false
		return m, nil

	case components.SpinnerTickMsg:
		m.chatList.TickSpinner()
		m.chat.TickSpinner()
		m.statusBar.TickDownloadSpinner()
		m.updateGifLoadingSpinner()
		m.updateVideoSpinner()
		m.updatePhotoSpinner()
		if m.messageSearch != nil {
			m.messageSearch.Update(msg)
		}
		if m.spinnerShouldTick() {
			return m, spinnerTickCmd()
		}
		m.spinnerTicking = false
		return m, nil

	case toastAnimTickMsg:
		m.toasts.StepToastAnim()
		if m.toasts.Animating() {
			return m, toastAnimTickCmd()
		}
		m.toastAnimTicking = false
		return m, nil

	case presenceTickMsg:
		if m.presenceShouldTick() {
			return m, presenceTickCmd()
		}
		m.presenceTicking = false
		return m, nil

	case components.TypingDotsTickMsg:
		if m.chat.IsTyping() {
			m.chat.TickTypingDots()
			return m, typingDotsTickCmd()
		}
		return m, nil

	case clearTypingMsg:
		if msg.serial == m.typingSerial {
			m.chat.ClearTypingLabel()
		}
		return m, nil

	case screens.AuthErrorMsg:
		if m.screen == ScreenLogin {
			return m.routeLoginError(m.loginErrorText(msg.Text, ""))
		}
		return m, nil

	case screens.AuthRequestMsg, screens.ConnectedMsg, screens.SlowConnectMsg, screens.LoginRefusedMsg:
		if m.screen == ScreenLogin {
			newLogin, cmd := m.login.Update(msg)
			m.login = newLogin.(screens.LoginModel)
			if _, ok := msg.(screens.AuthRequestMsg); ok {
				m.logo.SetState(components.LogoStateStatic)
			}
			return m, cmd
		}
		return m, nil

	case components.ComposerFlashOffMsg:
		// The composer's limit flash decays on a timer; without this route the
		// tick never lands and the border stays red (#126).
		if m.screen != ScreenMain {
			return m, nil
		}
		newPane, cmd := m.chat.Update(msg)
		m.chat = newPane.(*screens.ChatModel)
		return m, cmd

	case tea.PasteMsg:
		// The terminal's own paste (cmd+v, ctrl+shift+v) into a login field: a
		// code copied from another device, a password from a manager (#284).
		if m.screen == ScreenLogin {
			newLogin, cmd := m.login.Update(msg)
			m.login = newLogin.(screens.LoginModel)
			return m, cmd
		}
		if m.screen != ScreenMain {
			return m, nil
		}
		if m.palette != nil {
			newPalette, chosen, open := m.palette.Update(msg)
			m.palette = newPalette
			if !open {
				m.palette = nil
			}
			if chosen != "" {
				return m.runPaletteCommand(chosen)
			}
			return m, nil
		}
		if m.searchModel != nil {
			newSearch, cmd := m.searchModel.Update(msg)
			m.searchModel = newSearch
			return m, cmd
		}
		if m.messageSearch != nil {
			_, cmd := m.messageSearch.Update(msg)
			return m, cmd
		}
		if m.focus == FocusChat {
			newPane, cmd := m.chat.Update(msg)
			m.chat = newPane.(*screens.ChatModel)
			return m, cmd
		}
		return m, nil

	case stickerRecentMsg:
		if m.stickerPicker == nil {
			return m, nil
		}
		if msg.err != nil {
			m.stickerPicker.SetError("Failed to load recent stickers: " + msg.err.Error())
			return m, nil
		}
		m.stickerPicker.SetRecent(msg.items)
		return m, m.previewSelectedStickerCmd()

	case stickerSetsMsg:
		if m.stickerPicker == nil {
			return m, nil
		}
		if msg.err == nil {
			m.stickerPicker.SetPacks(msg.sets)
		}
		return m, nil

	case stickerSetLoadedMsg:
		if m.stickerPicker == nil {
			return m, nil
		}
		if msg.err != nil {
			m.stickerPicker.SetError("Failed to load sticker pack: " + msg.err.Error())
			return m, nil
		}
		m.stickerPicker.SetPackStickers(msg.setID, msg.items)
		return m, m.previewSelectedStickerCmd()

	case stickerSentMsg:
		if msg.err != nil {
			return m, m.retiringToast(components.ToastError, "sticker send failed: "+msg.err.Error())
		}
		return m, m.retiringToast(components.ToastInfo, "Sticker sent")
	}
	return m, nil
}
