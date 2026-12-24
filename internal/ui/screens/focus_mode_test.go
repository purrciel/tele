package screens

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sorokin-vladimir/tele/internal/core/project"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/sorokin-vladimir/tele/internal/ui/theme"
)

type focusTestReader struct {
	chats []domain.Chat
}

func (r focusTestReader) Chats() []domain.Chat                           { return r.chats }
func (r focusTestReader) GetChat(id int64) (domain.Chat, bool)           { return domain.Chat{}, false }
func (r focusTestReader) Runs(h domain.HistoryKey) []domain.Run          { return nil }
func (r focusTestReader) FolderFilters() []domain.FolderFilter           { return nil }
func (r focusTestReader) Topics(chatID int64) []domain.Topic             { return nil }
func (r focusTestReader) Topic(chatID int64, topicID int) (domain.Topic, bool) {
	return domain.Topic{}, false
}
func (r focusTestReader) Outbox(h domain.HistoryKey) []domain.OutboxEntry { return nil }
func (r focusTestReader) Account() project.AccountContents                { return project.AccountContents{} }

func TestTakesHold_ui_focus_mode(t *testing.T) {
	r := focusTestReader{chats: []domain.Chat{
		{ID: 1, Title: "Alice", Peer: domain.Peer{Type: domain.PeerUser, ID: 1}},
		{ID: 2, Title: "News", Peer: domain.Peer{Type: domain.PeerChannel, ID: 2}},
		{ID: 3, Title: "HelperBot", Peer: domain.Peer{Type: domain.PeerUser, ID: 3}, IsBot: true},
		{ID: 4, Title: "Friends", Peer: domain.Peer{Type: domain.PeerGroup, ID: 4}},
	}}

	all := project.BuildChatList(r, project.ChatListWindow{Folder: 0, Limit: 10, HideNoise: false})
	assert.Equal(t, 4, all.Total)

	focused := project.BuildChatList(r, project.ChatListWindow{Folder: 0, Limit: 10, HideNoise: true})
	assert.Equal(t, 2, focused.Total)
	assert.Equal(t, int64(1), focused.Rows[0].ID)
	assert.Equal(t, int64(4), focused.Rows[1].ID)
}

func TestTakesHold_ui_quiet_badges(t *testing.T) {
	base := theme.S().Body.Inline(true)
	channel := project.ChatRow{Kind: project.ChatKindChannel, Unread: 28}
	person := project.ChatRow{Kind: project.ChatKindUser, Unread: 3}
	mutedGroup := project.ChatRow{Kind: project.ChatKindGroup, Unread: 12, Muted: true}

	assert.Contains(t, rowIndicators(channel, base, false), "[28]")
	assert.NotContains(t, rowIndicators(channel, base, true), "[28]")
	assert.Contains(t, rowIndicators(channel, base, true), "•")

	assert.Contains(t, rowIndicators(mutedGroup, base, true), "•")
	assert.NotContains(t, rowIndicators(mutedGroup, base, true), "[12]")

	assert.Contains(t, rowIndicators(person, base, true), "[3]")
}
