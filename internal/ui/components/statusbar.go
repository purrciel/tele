package components

import (
	"fmt"
	"image/color"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

type StatusBar struct {
	width      int
	mode       keys.VimMode
	status     string
	verbose    bool
	lastKey    string
	activePane string
	keyMap     keys.KeyMap
	dlText     string  // active download indicator label, "" when idle
	dlSerial   int     // identifies the active download, for matched clears
	dlSpinner  Spinner // ping-pong spinner animated by TickDownloadSpinner
	// dlDone and dlTotal are the active transfer's bytes; a zero total means
	// none has been reported and only the label shows (#204).
	dlDone, dlTotal int64
	// attachStaged is true while a file is staged in the composer (chip shown);
	// pickerOpen is true while the file-picker overlay is open. Both drive hints.
	attachStaged bool
	pickerOpen   bool
	version      string // build version shown at the right edge, "" hides it
	// throttle says Telegram asked to wait, and how long is left (#212). It is
	// apart from status because status is cleared on every key press, and this
	// lasts until the wait is over.
	throttle string
	// hostAway says the window's host is away and being waited for (#210),
	// and lasts until it is back, as throttle does.
	hostAway       string
	visualHasGaps  bool
	chatListHidden bool
	ninjaMode      bool
	focusMode      bool
	unreadCount    int
}

func NewStatusBar(width int) *StatusBar {
	return &StatusBar{width: width, mode: keys.ModeNormal}
}

func (sb *StatusBar) SetWidth(w int)           { sb.width = w }
func (sb *StatusBar) SetMode(m keys.VimMode)   { sb.mode = m }
func (sb *StatusBar) SetStatus(s string)       { sb.status = s }
func (sb *StatusBar) Status() string           { return sb.status }
func (sb *StatusBar) SetVerbose(v bool)        { sb.verbose = v }
func (sb *StatusBar) SetLastKey(k string)      { sb.lastKey = k }
func (sb *StatusBar) SetActivePane(p string)   { sb.activePane = p }
func (sb *StatusBar) SetKeyMap(km keys.KeyMap) { sb.keyMap = km }
func (sb *StatusBar) SetAttachStaged(v bool)   { sb.attachStaged = v }
func (sb *StatusBar) SetPickerOpen(v bool)     { sb.pickerOpen = v }
func (sb *StatusBar) SetVersion(v string)      { sb.version = v }
func (sb *StatusBar) SetChatListHidden(v bool) { sb.chatListHidden = v }
func (sb *StatusBar) SetNinjaMode(v bool)      { sb.ninjaMode = v }
func (sb *StatusBar) SetFocusMode(v bool)      { sb.focusMode = v }
func (sb *StatusBar) SetUnreadCount(n int)     { sb.unreadCount = n }

func (sb *StatusBar) SetVisualHasGaps(v bool) { sb.visualHasGaps = v }

// SetThrottle shows s after the host's absence until it is set to "".
func (sb *StatusBar) SetThrottle(s string) { sb.throttle = s }

// SetHostAway shows s right after the mode label until it is set to "".
func (sb *StatusBar) SetHostAway(s string) { sb.hostAway = s }

// StartTransfer shows a transient, animated transfer indicator with label and
// returns the serial identifying it, so a later SetTransferProgress/ClearTransfer
// only touches this exact transfer (a newer StartTransfer supersedes it).
// Downloads and uploads share the slot: only one long transfer is shown at a
// time.
func (sb *StatusBar) StartTransfer(label string) int {
	sb.dlSerial++
	sb.dlText = label
	sb.dlDone, sb.dlTotal = 0, 0
	return sb.dlSerial
}

// SetTransferProgress shows how far the active transfer has come, ignoring a
// stale or superseded serial. The spinner keeps going beside it.
func (sb *StatusBar) SetTransferProgress(serial int, done, total int64) {
	if serial == sb.dlSerial {
		sb.dlDone, sb.dlTotal = done, total
	}
}

// ClearTransfer clears the indicator only when serial matches the current one,
// so a stale or superseded completion cannot wipe a newer transfer's indicator.
func (sb *StatusBar) ClearTransfer(serial int) {
	if serial == sb.dlSerial {
		sb.dlText = ""
	}
}

// StartDownload is the download-side name for StartTransfer.
func (sb *StatusBar) StartDownload(label string) int { return sb.StartTransfer(label) }

// DownloadActive reports whether a download indicator (animated spinner) is
// currently shown. Drives the spinner tick loop (issue #147).
func (sb *StatusBar) DownloadActive() bool { return sb.dlText != "" }

// ClearDownload is the download-side name for ClearTransfer.
func (sb *StatusBar) ClearDownload(serial int) { sb.ClearTransfer(serial) }

// TickDownloadSpinner advances the download indicator's spinner one frame.
func (sb *StatusBar) TickDownloadSpinner() {
	sb.dlSpinner.Tick()
}

func (sb *StatusBar) View() string {
	modeBg := theme.T().AccentModeNormal
	modeFg := theme.T().TextModeLabel
	label := "NAV"
	switch sb.activePane {
	case "chatlist":
		label = "CHATS"
	case "chat":
		label = "CHAT"
	case "folders":
		label = "FOLDERS"
	}
	switch sb.mode {
	case keys.ModeInsert:
		modeBg = theme.T().AccentModeInsert
		label = "WRITE"
	case keys.ModeVisual:
		label = "SELECT"
	}

	segs := []string{renderStatusPill(label, modeBg, modeFg)}
	if sb.ninjaMode {
		segs = append(segs, renderStatusPill("ninja", theme.T().UnreadReaction, theme.T().TextModeLabel))
	}
	if sb.focusMode {
		segs = append(segs, renderStatusPill("focus", theme.T().AccentInsert, theme.T().TextModeLabel))
	}
	if sb.unreadCount > 0 {
		uLabel := fmt.Sprintf("%d unread", sb.unreadCount)
		if sb.unreadCount > 99 {
			uLabel = "99+ unread"
		}
		segs = append(segs, renderStatusPill(uLabel, theme.T().AccentStatusBar, theme.T().TextModeLabel))
	}

	// First after the mode, because it explains why nothing else on screen is
	// moving. In the bar's own colours: the theme's warning colour is chosen
	// against the canvas, and the bar is a surface of its own.
	if sb.hostAway != "" {
		segs = append(segs, theme.S().Bar.Render(sb.hostAway))
	}
	if sb.throttle != "" {
		segs = append(segs, theme.S().Bar.Render(sb.throttle))
	}
	if sb.dlText != "" {
		text := sb.dlSpinner.View() + " " + sb.dlText
		if sb.dlTotal > 0 {
			text += " " + transferProgress(sb.dlDone, sb.dlTotal)
		}
		segs = append(segs, theme.S().Bar.Render(text))
	} else if sb.status != "" {
		segs = append(segs, theme.S().Bar.Render(sb.status))
	}
	if h := sb.hints(); h != "" {
		segs = append(segs, theme.S().Bar.Render(h))
	}
	if sb.verbose {
		segs = append(segs, theme.S().Bar.Render(fmt.Sprintf("pane:%s key:%s", sb.activePane, sb.lastKey)))
	}

	sep := theme.S().Bar.Render(" ")
	left := strings.Join(segs, sep)
	if sb.width > 0 && lipgloss.Width(left) > sb.width {
		left = xansi.Truncate(left, sb.width, "…")
	}

	// The version sits flush right, separated from the hints by at least one
	// space. It is dropped first when the bar runs out of room: hints and
	// transfer progress are worth more than the build number.
	if ver := versionLabel(sb.version); ver != "" {
		if gap := sb.width - lipgloss.Width(left) - lipgloss.Width(ver); gap >= 1 {
			// Filler and version each set their own colors: the segments before
			// them end with a reset, so an enclosing style would not survive.
			// canvas:ok rendered through Bar, which paints the status-bar surface.
			return left + theme.S().Bar.Render(strings.Repeat(" ", gap)) + theme.S().Bar.Render(ver)
		}
	}
	return theme.S().Bar.Width(sb.width).Render(left)
}

// renderStatusPill draws a Material 3 rounded pill chip using the active
// theme's wallpaper-derived tokens over the status-bar surface.
func renderStatusPill(label string, bg, fg color.Color) string {
	capStyle := theme.NewStyle().Background(theme.T().SurfaceStatusBar).Foreground(bg)
	bodyStyle := theme.NewStyle().Background(bg).Foreground(fg).Bold(true)
	return capStyle.Render("") + bodyStyle.Render(" "+label+" ") + capStyle.Render("")
}

// transferProgress renders "42% · 168/400 MB". Both sizes are in the unit of
// the whole, so the pair reads as one quantity, and carry a decimal only when
// the whole is under ten of that unit: below that a whole number moves too
// seldom to show progress (#204).
func transferProgress(done, total int64) string {
	pct := min(done*100/total, 100)
	const unit = 1024
	div, prefix := int64(1), ""
	for i := 0; total/div >= unit && i < len("KMGT"); i++ {
		div *= unit
		prefix = string("KMGT"[i])
	}
	verb := "%.0f"
	if total/div < 10 {
		verb = "%.1f"
	}
	format := "%d%% · " + verb + "/" + verb + " %sB"
	return fmt.Sprintf(format, pct, float64(done)/float64(div), float64(total)/float64(div), prefix)
}

// versionLabel formats the build version for the bar: local builds keep their
// "dev" marker, releases get a "v" prefix (goreleaser injects a bare "1.2.3").
func versionLabel(v string) string {
	if v == "" || v == "dev" || strings.HasPrefix(v, "v") {
		return v
	}
	return "v" + v
}

// footerKind classifies a footer hint item.
type footerKind int

const (
	fiSingle footerKind = iota
	fiNav
	fiLiteral
)

// footerItem is one hint in a status-bar profile. For fiSingle/fiNav the label
// comes from keys.Describe(ctx, action) unless labelOverride is set; keys come
// from KeyFor. For fiLiteral, keyword is the accented word and text its
// description.
type footerItem struct {
	kind          footerKind
	ctx           keys.Context
	action        keys.Action // fiSingle
	down, up      keys.Action // fiNav
	keyword, text string      // fiLiteral
	labelOverride string      // optional wording override (state-specific)
	keyFirst      bool
}

// hints selects the profile for the current state and renders it. Wording is
// sourced from keys.Describe so it never drifts from the bindings.
func (sb *StatusBar) hints() string {
	if sb.keyMap == nil {
		return ""
	}
	a := sb.accentStyle()
	items := sb.profile()
	parts := make([]string, 0, len(items))
	for _, it := range items {
		parts = append(parts, sb.renderFooterItem(it, a))
	}
	return joinHints(parts...)
}

func (sb *StatusBar) profile() []footerItem {
	switch {
	case sb.pickerOpen:
		return []footerItem{
			{kind: fiLiteral, keyword: "type", text: "filter"},
			{kind: fiSingle, ctx: keys.ContextFilePicker, action: keys.ActionConfirm},
			{kind: fiSingle, ctx: keys.ContextFilePicker, action: keys.ActionCancel},
		}
	case sb.activePane == "chat" && sb.mode == keys.ModeInsert && sb.attachStaged:
		return []footerItem{
			{kind: fiSingle, ctx: keys.ContextComposer, action: keys.ActionConfirm},
			{kind: fiSingle, ctx: keys.ContextComposer, action: keys.ActionToggleSendAs},
			{kind: fiSingle, ctx: keys.ContextComposer, action: keys.ActionNormal},
		}
	case sb.activePane == "chat" && sb.attachStaged:
		return []footerItem{
			{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionInsert, labelOverride: "caption"},
			{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionCancelUpload},
		}
	case sb.activePane == "folders":
		return []footerItem{
			{kind: fiNav, ctx: keys.ContextFolders, down: keys.ActionDown, up: keys.ActionUp},
			{kind: fiSingle, ctx: keys.ContextFolders, action: keys.ActionConfirm},
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionToggleChatList, labelOverride: "hide"},
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionShowHelp},
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionQuit},
		}
	case sb.activePane == "chat" && sb.mode == keys.ModeVisual:
		items := []footerItem{{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionCopyMessage, keyFirst: true}}
		if !sb.visualHasGaps {
			items = append(items, footerItem{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionCopyWithNames, keyFirst: true})
		}
		return append(items,
			footerItem{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionVisualMark, keyFirst: true},
			footerItem{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionVisualSelect, keyFirst: true},
			footerItem{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionNormal, labelOverride: "exit", keyFirst: true},
		)
	case sb.activePane == "chat" && sb.mode == keys.ModeInsert:
		return []footerItem{
			{kind: fiSingle, ctx: keys.ContextComposer, action: keys.ActionConfirm},
			{kind: fiSingle, ctx: keys.ContextComposer, action: keys.ActionPasteImage},
			{kind: fiSingle, ctx: keys.ContextComposer, action: keys.ActionNormal},
		}
	case sb.activePane == "chat":
		items := []footerItem{
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionCommandPalette, keyFirst: true},
			{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionConfirm},
			{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionReply, keyFirst: true},
			{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionOpenExternal, keyFirst: true, labelOverride: "viewer"},
		}
		if sb.width >= 115 {
			items = append(items,
				footerItem{kind: fiNav, ctx: keys.ContextChat, down: keys.ActionCursorDown, up: keys.ActionCursorUp},
				footerItem{kind: fiNav, ctx: keys.ContextChat, down: keys.ActionScrollHalfDown, up: keys.ActionScrollHalfUp, labelOverride: "scroll"},
				footerItem{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionAttach})
		}
		if sb.width >= 140 {
			items = append(items, footerItem{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionOpenInViewer}, footerItem{kind: fiSingle, ctx: keys.ContextChat, action: keys.ActionCopyMessage})
		}
		if sb.chatListHidden {
			items = append(items, footerItem{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionToggleChatList, labelOverride: "show"})
		}
		return append(items,
			footerItem{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionShowHelp},
			footerItem{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionQuit},
		)
	case sb.activePane == "chatlist":
		return []footerItem{
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionCommandPalette, keyFirst: true},
			{kind: fiNav, ctx: keys.ContextChatList, down: keys.ActionDown, up: keys.ActionUp},
			{kind: fiSingle, ctx: keys.ContextChatList, action: keys.ActionConfirm},
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionFocusNext, keyFirst: true, labelOverride: "messages"},
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionChatSearch},
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionToggleChatList, labelOverride: "hide"},
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionShowHelp},
			{kind: fiSingle, ctx: keys.ContextGlobal, action: keys.ActionQuit},
		}
	}
	return nil
}

func (sb *StatusBar) renderFooterItem(it footerItem, accent lipgloss.Style) string {
	switch it.kind {
	case fiLiteral:
		return hintLiteral(it.keyword, it.text, accent)
	case fiNav:
		desc := it.labelOverride
		if desc == "" {
			if lbl, ok := keys.Describe(it.ctx, it.down); ok {
				desc = lbl.Short
			}
		}
		downKey := sb.keyMap.KeyFor(it.ctx, it.down)
		upKey := sb.keyMap.KeyFor(it.ctx, it.up)
		return hintNav(downKey, upKey, desc, accent)
	default: // fiSingle
		desc := it.labelOverride
		if desc == "" {
			if lbl, ok := keys.Describe(it.ctx, it.action); ok {
				desc = lbl.Short
			}
		}
		key := sb.keyMap.KeyFor(it.ctx, it.action)
		if it.action == keys.ActionOpenExternal && key == "O" {
			key = "Shift+O"
		}
		if it.keyFirst {
			return hintKeyFirst(key, desc, accent)
		}
		return hintKey(key, desc, accent)
	}
}

func hintKey(key, desc string, accent lipgloss.Style) string {
	if key == "" {
		return ""
	}
	text, spans := hintLayout(key, desc)
	return applyAccent(text, spans, theme.S().Bar, accent)
}

func hintKeyFirst(key, desc string, accent lipgloss.Style) string {
	if key == "" {
		return ""
	}
	text, spans := keyFirstLayout(key, desc)
	return applyAccent(text, spans, theme.S().Bar, accent)
}

func keyFirstLayout(key, desc string) (string, []span) {
	return key + " " + desc, []span{{0, utf8.RuneCountInString(key)}}
}

func hintNav(downKey, upKey, desc string, accent lipgloss.Style) string {
	text, spans := navLayout(downKey, upKey, desc)
	if text == "" {
		return ""
	}
	return applyAccent(text, spans, theme.S().Bar, accent)
}

// hintLiteral renders a non-key keyword (e.g. the picker's "type" filter hint)
// as an accented indicator followed by the plain description.
func hintLiteral(keyword, desc string, accent lipgloss.Style) string {
	return applyAccent(keyword+" "+desc, []span{{0, utf8.RuneCountInString(keyword)}}, theme.S().Bar, accent)
}

func joinHints(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, theme.S().Bar.Render(" · "))
}

// span is a rune range [lo,hi) within a hint's visible text that should be
// rendered in the accent color.
type span struct{ lo, hi int }

const enterGlyph = "↵"

// hintLayout computes the visible text for a single-key hint plus the accent
// spans, implementing the btop rules: a single letter present in the word is
// highlighted in place; enter/return becomes a trailing glyph; otherwise the
// key is rendered as an accented prefix.
func hintLayout(key, desc string) (string, []span) {
	switch key {
	case "":
		return desc, nil
	case "enter", "return":
		text := desc + " " + enterGlyph
		lo := utf8.RuneCountInString(desc) + 1
		return text, []span{{lo, lo + 1}}
	}
	if utf8.RuneCountInString(key) == 1 {
		r, _ := utf8.DecodeRuneInString(key)
		if unicode.IsLetter(r) {
			if i := wordRuneIndex(desc, r); i >= 0 {
				// Show the highlighted letter in the key's exact case so it reads as
				// the actual keystroke: "Reply" with key r renders "reply", while
				// "Open photo externally" with the Shift key O keeps its capital O.
				rs := []rune(desc)
				rs[i] = r
				return string(rs), []span{{i, i + 1}}
			}
		}
	}
	// Prefix form: accented key, then the plain word.
	return keyFirstLayout(key, desc)
}

// wordRuneIndex returns the rune index of the first case-insensitive match of
// r in word, or -1 when absent.
func wordRuneIndex(word string, r rune) int {
	target := unicode.ToLower(r)
	for i, c := range []rune(word) {
		if unicode.ToLower(c) == target {
			return i
		}
	}
	return -1
}

// navLayout computes the visible text and accent spans for a navigation pair
// (down/up keys sharing one description). A vertical arrow pair renders as
// "↑ desc ↓" glyphs; any other pair renders as an accented "down/up" prefix
// with a collapsed shared modifier (ctrl+j / ctrl+k -> ctrl+j/k).
func navLayout(downKey, upKey, desc string) (string, []span) {
	if downKey == "" && upKey == "" {
		return "", nil
	}
	if downKey == "down" && upKey == "up" {
		text := "↑ " + desc + " ↓"
		hi := utf8.RuneCountInString(text)
		return text, []span{{0, 1}, {hi - 1, hi}}
	}
	if downKey == "pgdown" && upKey == "pgup" {
		text := "PgUp/PgDn " + desc
		return text, []span{{0, utf8.RuneCountInString("PgUp/PgDn")}}
	}
	combo := DisplayKey(downKey) + "/" + DisplayKey(upKey)
	if i := strings.LastIndex(downKey, "+"); i >= 0 {
		prefix := downKey[:i+1]
		if strings.HasPrefix(upKey, prefix) {
			combo = downKey + "/" + upKey[len(prefix):]
		}
	}
	return combo + " " + desc, []span{{0, utf8.RuneCountInString(combo)}}
}

// DisplayKey gives named keys the label they carry on a keyboard.
func DisplayKey(k string) string {
	if strings.HasPrefix(k, "alt+") {
		return "alt+" + DisplayKey(k[len("alt+"):])
	}
	switch k {
	case "down":
		return "↓"
	case "up":
		return "↑"
	case "left":
		return "←"
	case "right":
		return "→"
	case "enter":
		return "Enter"
	case "esc":
		return "Esc"
	case "space":
		return "Space"
	case "pgup":
		return "PgUp"
	case "pgdown":
		return "PgDn"
	case "home":
		return "Home"
	case "end":
		return "End"
	case "tab":
		return "Tab"
	case "shift+tab":
		return "Shift+Tab"
	}
	return k
}

// navPairLabel formats a list's down/up keys as one compact hint key.
func navPairLabel(km keys.KeyMap, ctx keys.Context) string {
	down := km.KeyFor(ctx, keys.ActionDown)
	up := km.KeyFor(ctx, keys.ActionUp)
	if down == "down" && up == "up" {
		return "↑/↓"
	}
	return DisplayKey(down) + "/" + DisplayKey(up)
}

// applyAccent renders each accent span of text in the accent style and every
// other run in the base style. Each run sets its own colors so they survive the
// reset sequences emitted between runs. Spans must be sorted and non-overlapping.
func applyAccent(text string, spans []span, base, accent lipgloss.Style) string {
	if len(spans) == 0 {
		return base.Render(text)
	}
	rs := []rune(text)
	var b strings.Builder
	i := 0
	for _, sp := range spans {
		if sp.lo > i {
			b.WriteString(base.Render(string(rs[i:sp.lo])))
		}
		b.WriteString(accent.Render(string(rs[sp.lo:sp.hi])))
		i = sp.hi
	}
	if i < len(rs) {
		b.WriteString(base.Render(string(rs[i:])))
	}
	return b.String()
}

// accentStyle returns the key-accent style for the current mode: the accent in
// NAV, the insert accent in WRITE, both over the bar background.
func (sb *StatusBar) accentStyle() lipgloss.Style {
	fg := theme.T().AccentStatusBar
	if sb.mode == keys.ModeInsert {
		fg = theme.T().AccentInsert
	}
	return theme.NewStyle().Background(theme.T().SurfaceStatusBar).Foreground(fg)
}
