package screens

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/components"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/layout"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

// FolderSelectedMsg is emitted when the user confirms a folder selection.
// Filter is nil when "All Chats" is selected.
type FolderSelectedMsg struct {
	Filter *domain.FolderFilter
}

var allChatsFilter = domain.FolderFilter{ID: 0, Title: "All Chats"}

var archiveFilter = domain.FolderFilter{ID: domain.ArchiveFolderID, Title: "Archive"}

type FoldersModel struct {
	folders      []domain.FolderFilter // computed: [AllChats] + realFolders + (Archive?)
	realFolders  []domain.FolderFilter
	showArchive  bool
	cursor       int
	activeIdx    int
	offset       int
	width        int
	height       int
	focused      bool
	unreadCounts map[int]int
}

func NewFoldersModel() *FoldersModel {
	m := &FoldersModel{unreadCounts: make(map[int]int)}
	m.rebuild()
	return m
}

func (m *FoldersModel) SetFolders(folders []domain.FolderFilter) {
	m.realFolders = folders
	m.rebuild()
}

// SetArchivePresent shows or hides the Archive virtual folder entry. The
// Archive entry appears only while at least one archived chat exists, so an
// empty Archive is never drawn.
func (m *FoldersModel) SetArchivePresent(present bool) {
	if m.showArchive == present {
		return
	}
	m.showArchive = present
	m.rebuild()
}

// rebuild recomputes the folder list (All Chats, real folders, optional
// Archive) while preserving the cursor and active selection by filter ID.
func (m *FoldersModel) rebuild() {
	cursorID := m.idAt(m.cursor)
	activeID := m.idAt(m.activeIdx)

	folders := make([]domain.FolderFilter, 0, len(m.realFolders)+2)
	folders = append(folders, allChatsFilter)
	folders = append(folders, m.realFolders...)
	if m.showArchive {
		folders = append(folders, archiveFilter)
	}
	m.folders = folders

	m.cursor = m.indexOfID(cursorID)
	m.activeIdx = m.indexOfID(activeID)
	m.ensureCursorVisible()
}

func (m *FoldersModel) idAt(idx int) int {
	if idx >= 0 && idx < len(m.folders) {
		return m.folders[idx].ID
	}
	return 0
}

func (m *FoldersModel) indexOfID(id int) int {
	for i, f := range m.folders {
		if f.ID == id {
			return i
		}
	}
	return 0 // fall back to All Chats
}

func (m *FoldersModel) SetFocused(focused bool) { m.focused = focused }
func (m *FoldersModel) Focused() bool           { return m.focused }
func (m *FoldersModel) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.ensureCursorVisible()
}
func (m *FoldersModel) SetUnreadCounts(counts map[int]int) { m.unreadCounts = counts }
func (m *FoldersModel) Cursor() int                        { return m.cursor }
func (m *FoldersModel) ActiveIndex() int                   { return m.activeIdx }

// clampedOffset returns the scroll offset keeping cursor inside the visible
// viewport and within [0, max(0, len(folders)-height)].
func (m *FoldersModel) clampedOffset() int {
	if m.height <= 0 || len(m.folders) <= m.height {
		return 0
	}
	off := m.offset
	if m.cursor < off {
		off = m.cursor
	}
	if m.cursor >= off+m.height {
		off = m.cursor - m.height + 1
	}
	maxOff := len(m.folders) - m.height
	if off > maxOff {
		off = maxOff
	}
	if off < 0 {
		off = 0
	}
	return off
}

func (m *FoldersModel) ensureCursorVisible() {
	m.offset = m.clampedOffset()
}

func (m *FoldersModel) halfStep() int {
	step := m.height * 2 / 3
	if step < 1 {
		step = 1
	}
	return step
}

// ScrollInfo reports the folders pane scroll position for the scrollbar.
func (m *FoldersModel) ScrollInfo() components.ScrollInfo {
	return components.ScrollInfo{Total: len(m.folders), Visible: m.height, Offset: m.clampedOffset()}
}
func (m *FoldersModel) Folders() []domain.FolderFilter { return m.folders }
func (m *FoldersModel) Context() keys.Context          { return keys.ContextFolders }

// SelectIndex activates the folder at 0-based screen index idx (0 = All Chats),
// moves the cursor there, and returns its filter (nil for All Chats).
func (m *FoldersModel) SelectIndex(idx int) (*domain.FolderFilter, bool) {
	if idx < 0 || idx >= len(m.folders) {
		return nil, false
	}
	m.activeIdx = idx
	m.cursor = idx
	m.ensureCursorVisible()
	return m.SelectedFilter(), true
}

// SelectByID activates the folder with the given filter ID (0 = All Chats).
func (m *FoldersModel) SelectByID(id int) (*domain.FolderFilter, bool) {
	for i, f := range m.folders {
		if f.ID == id {
			return m.SelectIndex(i)
		}
	}
	return nil, false
}

// StepActive moves the active folder by delta (-1 for previous, +1 for next),
// clamped to the ends of the list. Returns ok=false when already at the edge.
func (m *FoldersModel) StepActive(delta int) (*domain.FolderFilter, bool) {
	if len(m.folders) <= 1 || delta == 0 {
		return nil, false
	}
	next := m.activeIdx + delta
	if next < 0 {
		next = 0
	}
	if next >= len(m.folders) {
		next = len(m.folders) - 1
	}
	if next == m.activeIdx {
		return nil, false
	}
	return m.SelectIndex(next)
}

// SelectedFilter returns the currently active filter. Nil means All Chats.
func (m *FoldersModel) SelectedFilter() *domain.FolderFilter {
	if m.activeIdx == 0 {
		return nil
	}
	f := m.folders[m.activeIdx]
	return &f
}

func (m *FoldersModel) HasFolders() bool {
	return len(m.folders) > 1
}

func (m *FoldersModel) Init() tea.Cmd { return nil }

func (m FoldersModel) Update(msg tea.Msg) (layout.Pane, tea.Cmd) {
	if !m.focused {
		return &m, nil
	}
	action, ok := msg.(keys.ActionMsg)
	if !ok {
		return &m, nil
	}
	switch action.Action {
	case keys.ActionDown:
		if m.cursor < len(m.folders)-1 {
			m.cursor++
			m.ensureCursorVisible()
		}
	case keys.ActionUp:
		if m.cursor > 0 {
			m.cursor--
			m.ensureCursorVisible()
		}
	case keys.ActionGoTop:
		m.cursor = 0
		m.ensureCursorVisible()
	case keys.ActionGoBottom:
		if len(m.folders) > 0 {
			m.cursor = len(m.folders) - 1
			m.ensureCursorVisible()
		}
	case keys.ActionScrollHalfDown:
		if len(m.folders) > 0 {
			m.cursor += m.halfStep()
			if m.cursor >= len(m.folders) {
				m.cursor = len(m.folders) - 1
			}
			m.ensureCursorVisible()
		}
	case keys.ActionScrollHalfUp:
		m.cursor -= m.halfStep()
		if m.cursor < 0 {
			m.cursor = 0
		}
		m.ensureCursorVisible()
	case keys.ActionConfirm:
		m.activeIdx = m.cursor
		m.ensureCursorVisible()
		var f *domain.FolderFilter
		if m.activeIdx > 0 {
			ff := m.folders[m.activeIdx]
			f = &ff
		}
		return &m, func() tea.Msg { return FolderSelectedMsg{Filter: f} }
	}
	return &m, nil
}

func (m FoldersModel) View() string {
	start := m.clampedOffset()
	end := len(m.folders)
	if m.height > 0 && start+m.height < end {
		end = start + m.height
	}
	var lines []string
	for i := start; i < end; i++ {
		f := m.folders[i]
		label := m.formatEntry(i, f, i == m.activeIdx)
		// formatEntry returns plain text, so the whole label can be styled at
		// once: there is no inner run whose reset would cut the colour short.
		style := theme.S().Body
		if i == m.cursor && m.focused {
			style = theme.S().SelectedFolder
		} else if i == m.activeIdx {
			style = theme.S().BodyBold
		}
		lines = append(lines, style.Render(label))
	}
	return joinLines(lines)
}

func (m FoldersModel) formatEntry(idx int, f domain.FolderFilter, active bool) string {
	badge := ""
	if f.ID != 0 {
		if n, ok := m.unreadCounts[f.ID]; ok && n > 0 {
			if n > 99 {
				badge = "[99+]"
			} else {
				badge = fmt.Sprintf("[%d]", n)
			}
		}
	}
	prefix := "  "
	if active {
		prefix = "▶ "
	}
	if idx >= 0 && idx < 9 {
		prefix += fmt.Sprintf("%d ", idx+1)
	} else {
		prefix += "  "
	}
	nameWidth := m.width - lipgloss.Width(prefix) - lipgloss.Width(badge)
	if badge != "" {
		nameWidth-- // reserve 1 col for separator space
	}
	if nameWidth < 1 {
		nameWidth = 1
	}
	name := components.TruncateText(f.Title, nameWidth)
	line := prefix + padRight(name, nameWidth)
	if badge != "" {
		line += " " + badge
	}
	return line
}

func padRight(s string, width int) string {
	w := lipgloss.Width(s)
	if w >= width {
		return s
	}
	for i := w; i < width; i++ {
		s += " "
	}
	return s
}

func joinLines(lines []string) string {
	return strings.Join(lines, "\n")
}
