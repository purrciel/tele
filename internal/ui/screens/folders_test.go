package screens_test

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/keys"
	"github.com/sorokin-vladimir/tele/internal/ui/screens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testFolders = []domain.FolderFilter{
	{ID: 1, Title: "Work"},
	{ID: 2, Title: "Personal"},
}

func TestFolders_ShowsAllChatsAndFolders(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders(testFolders)
	m.SetSize(16, 20)
	view := m.View()
	assert.Contains(t, view, "All Chats")
	assert.Contains(t, view, "Work")
	assert.Contains(t, view, "Personal")
}

func TestFolders_ShowsBadge(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders(testFolders)
	m.SetSize(16, 20)
	m.SetUnreadCounts(map[int]int{1: 3})
	view := m.View()
	assert.Contains(t, view, "[3]")
}

func TestFolders_DefaultSelectedIsAllChats(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders(testFolders)
	assert.Nil(t, m.SelectedFilter())
}

func TestFolders_Down_MovesCursor(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders(testFolders)
	m.SetFocused(true)
	newPane, _ := m.Update(keys.ActionMsg{Action: keys.ActionDown})
	fm := newPane.(*screens.FoldersModel)
	assert.Equal(t, 1, fm.Cursor())
}

func TestFolders_Enter_EmitsFolderSelectedMsg(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders(testFolders)
	m.SetFocused(true)
	// Move to "Work" (index 1)
	newPane, _ := m.Update(keys.ActionMsg{Action: keys.ActionDown})
	fm := newPane.(*screens.FoldersModel)
	_, cmd := fm.Update(keys.ActionMsg{Action: keys.ActionConfirm})
	require.NotNil(t, cmd)
	msg := cmd()
	sel, ok := msg.(screens.FolderSelectedMsg)
	require.True(t, ok)
	require.NotNil(t, sel.Filter)
	assert.Equal(t, 1, sel.Filter.ID)
}

func TestFolders_Enter_AllChats_EmitsNilFilter(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders(testFolders)
	m.SetFocused(true)
	_, cmd := m.Update(keys.ActionMsg{Action: keys.ActionConfirm})
	require.NotNil(t, cmd)
	msg := cmd()
	sel, ok := msg.(screens.FolderSelectedMsg)
	require.True(t, ok)
	assert.Nil(t, sel.Filter, "All Chats returns nil filter")
}

func TestFolders_NotFocused_IgnoresKeys(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders(testFolders)
	m.SetFocused(false)
	newPane, _ := m.Update(keys.ActionMsg{Action: keys.ActionDown})
	fm := newPane.(*screens.FoldersModel)
	assert.Equal(t, 0, fm.Cursor())
}

func TestFolders_ExactFitNameHasSpaceBeforeBadge(t *testing.T) {
	// "Russia news" = 11 visual cols; prefix "  2 " = 4; badge "[3]" = 3; separator = 1
	// exact fit: width = 11+4+3+1 = 19 → nameWidth = 19-4-3-1 = 11 = exact fit, no padRight padding
	// space must come from the explicit separator, not from padRight
	f := domain.FolderFilter{ID: 1, Title: "Russia news"}
	m := screens.NewFoldersModel()
	m.SetFolders([]domain.FolderFilter{f})
	m.SetSize(19, 10)
	m.SetUnreadCounts(map[int]int{1: 3})
	view := m.View()
	assert.Contains(t, view, "Russia news [3]", "non-truncated name must have space before badge")
}

func TestFolders_View_ShowsFilledArrowOnActiveItem(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders(testFolders)
	m.SetSize(16, 20)
	view := m.View()
	lines := strings.Split(view, "\n")
	require.NotEmpty(t, lines)
	assert.Contains(t, lines[0], "▶", "active item must show ▶")
	assert.NotContains(t, lines[0], "▸", "old icon ▸ must not appear")
}

func TestFolders_TruncatedBadgeFitsWidth(t *testing.T) {
	long := domain.FolderFilter{ID: 3, Title: "Russia newsletter"}
	m := screens.NewFoldersModel()
	m.SetFolders([]domain.FolderFilter{long})
	m.SetSize(16, 20) // inner width: outer(18) - 2 borders
	m.SetUnreadCounts(map[int]int{3: 24})
	view := m.View()
	// The title must be truncated (with ellipsis) and badge must fit
	assert.Contains(t, view, "… [24]", "truncated name + badge must be separated by a space")
	assert.NotContains(t, view, "newsletter", "full title must not be visible")
	// Each rendered line must fit in the inner width
	for _, line := range strings.Split(view, "\n") {
		w := lipgloss.Width(line)
		assert.LessOrEqual(t, w, 16, "line %q must fit in inner width 16", line)
	}
}

func TestFolders_ArchiveAppearsOnlyWhenPresent(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders([]domain.FolderFilter{{ID: 7, Title: "Work"}})

	// No archived chats yet: no Archive entry.
	for _, f := range m.Folders() {
		require.NotEqual(t, domain.ArchiveFolderID, f.ID, "archive must be hidden when empty")
	}

	// Archived chat exists: Archive entry appears last.
	m.SetArchivePresent(true)
	folders := m.Folders()
	last := folders[len(folders)-1]
	assert.Equal(t, domain.ArchiveFolderID, last.ID)
	assert.Equal(t, "Archive", last.Title)

	// Becomes empty again: Archive entry disappears.
	m.SetArchivePresent(false)
	for _, f := range m.Folders() {
		require.NotEqual(t, domain.ArchiveFolderID, f.ID)
	}
}

func TestFolders_ArchivePreservesSelectionByID(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders([]domain.FolderFilter{{ID: 7, Title: "Work"}})
	m.SetArchivePresent(true)

	// Move cursor to the Work folder (index 1). Update returns a new pane.
	m.SetFocused(true)
	p, _ := m.Update(keys.ActionMsg{Action: keys.ActionDown})
	m = p.(*screens.FoldersModel)
	require.Equal(t, 1, m.Cursor())

	// Toggling archive presence must not move the cursor off Work.
	m.SetArchivePresent(false)
	assert.Equal(t, 1, m.Cursor())
}

func TestFoldersModel_ScrollInfo(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders([]domain.FolderFilter{{ID: 1, Title: "A"}, {ID: 2, Title: "B"}})
	m.SetSize(18, 10)
	info := m.ScrollInfo()
	assert.Equal(t, 10, info.Visible)
	assert.Equal(t, 0, info.Offset)
	assert.LessOrEqual(t, info.Total, info.Visible) // fits => no thumb
}

func TestFolders_ShowsNumbersNextToFirstNineEntries(t *testing.T) {
	var many []domain.FolderFilter
	for i := 1; i <= 10; i++ {
		many = append(many, domain.FolderFilter{ID: i, Title: "F" + string(rune('A'+i-1))})
	}
	m := screens.NewFoldersModel()
	m.SetFolders(many)
	m.SetSize(16, 20)
	lines := strings.Split(m.View(), "\n")
	require.Len(t, lines, 11)
	assert.Contains(t, lines[0], "▶ 1 All Chats")
	assert.Contains(t, lines[1], "  2 FA")
	assert.Contains(t, lines[8], "  9 FH")
	assert.NotContains(t, lines[9], "10")
	assert.Contains(t, lines[9], "    FI")
}

func TestFolders_LongListScrollsWithHomeEndPgUpPgDn(t *testing.T) {
	var many []domain.FolderFilter
	for i := 1; i <= 14; i++ {
		many = append(many, domain.FolderFilter{ID: i, Title: "Folder " + string(rune('A'+i-1))})
	}
	m := screens.NewFoldersModel()
	m.SetFolders(many) // 15 items total: All Chats + 14 folders
	m.SetSize(16, 5)
	m.SetFocused(true)

	// Initially clipped to first 5 entries.
	lines := strings.Split(m.View(), "\n")
	require.Len(t, lines, 5)
	assert.Contains(t, lines[0], "All Chats")
	assert.Contains(t, lines[4], "Folder D")
	assert.Equal(t, 0, m.ScrollInfo().Offset)

	// Move down past viewport height: scrolls down so cursor stays visible.
	for range 6 {
		p, _ := m.Update(keys.ActionMsg{Action: keys.ActionDown})
		m = p.(*screens.FoldersModel)
	}
	assert.Equal(t, 6, m.Cursor())
	assert.Equal(t, 2, m.ScrollInfo().Offset)
	lines = strings.Split(m.View(), "\n")
	require.Len(t, lines, 5)
	assert.Contains(t, lines[0], "Folder B")
	assert.Contains(t, lines[4], "Folder F")

	// End jumps to the bottom entry and scrolls to the last window.
	p, _ := m.Update(keys.ActionMsg{Action: keys.ActionGoBottom})
	m = p.(*screens.FoldersModel)
	assert.Equal(t, 14, m.Cursor())
	assert.Equal(t, 10, m.ScrollInfo().Offset)
	assert.Contains(t, m.View(), "Folder N")
	assert.NotContains(t, m.View(), "All Chats")

	// PgUp moves upward by a page step and scrolls with it.
	p, _ = m.Update(keys.ActionMsg{Action: keys.ActionScrollHalfUp})
	m = p.(*screens.FoldersModel)
	assert.Less(t, m.Cursor(), 14)

	// PgDn moves back down.
	before := m.Cursor()
	p, _ = m.Update(keys.ActionMsg{Action: keys.ActionScrollHalfDown})
	m = p.(*screens.FoldersModel)
	assert.Greater(t, m.Cursor(), before)

	// Home returns to All Chats at offset 0.
	p, _ = m.Update(keys.ActionMsg{Action: keys.ActionGoTop})
	m = p.(*screens.FoldersModel)
	assert.Equal(t, 0, m.Cursor())
	assert.Equal(t, 0, m.ScrollInfo().Offset)
	assert.Contains(t, m.View(), "All Chats")
}

func TestFolders_SelectIndexAndStepActive(t *testing.T) {
	m := screens.NewFoldersModel()
	m.SetFolders(testFolders)
	m.SetSize(16, 2)

	// Step right from All Chats -> Work -> Personal, then clamp.
	f, ok := m.StepActive(1)
	require.True(t, ok)
	require.NotNil(t, f)
	assert.Equal(t, 1, f.ID)
	assert.Equal(t, 1, m.ActiveIndex())

	f, ok = m.StepActive(1)
	require.True(t, ok)
	require.NotNil(t, f)
	assert.Equal(t, 2, f.ID)
	assert.Equal(t, 1, m.ScrollInfo().Offset, "activating off-screen folder scrolls it into view")

	_, ok = m.StepActive(1)
	assert.False(t, ok, "stepping past last folder is a no-op")

	// Direct jump to index 0 selects All Chats (nil filter).
	f, ok = m.SelectIndex(0)
	require.True(t, ok)
	assert.Nil(t, f)
	assert.Equal(t, 0, m.ActiveIndex())
	assert.Equal(t, 0, m.ScrollInfo().Offset)

	_, ok = m.SelectIndex(8)
	assert.False(t, ok, "out-of-range index returns false")
}
