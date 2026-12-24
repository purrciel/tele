package tg

import (
	"testing"
	"time"

	gotdtg "github.com/gotd/td/tg"
	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestConvertUserStatus(t *testing.T) {
	ts := int(time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC).Unix())

	assert.Equal(t, domain.Presence{Kind: domain.PresenceOnline}, convertUserStatus(&gotdtg.UserStatusOnline{}, false, false))
	assert.Equal(t, domain.Presence{Kind: domain.PresenceOffline, LastSeen: time.Unix(int64(ts), 0)}, convertUserStatus(&gotdtg.UserStatusOffline{WasOnline: ts}, false, false))
	assert.Equal(t, domain.Presence{Kind: domain.PresenceRecently}, convertUserStatus(&gotdtg.UserStatusRecently{}, false, false))
	assert.Equal(t, domain.Presence{Kind: domain.PresenceLastWeek}, convertUserStatus(&gotdtg.UserStatusLastWeek{}, false, false))
	assert.Equal(t, domain.Presence{Kind: domain.PresenceLastMonth}, convertUserStatus(&gotdtg.UserStatusLastMonth{}, false, false))
	assert.Equal(t, domain.Presence{Kind: domain.PresenceLongAgo}, convertUserStatus(&gotdtg.UserStatusEmpty{}, false, false))

	// Bots and Saved Messages (self) keep unknown presence.
	assert.Equal(t, domain.Presence{}, convertUserStatus(&gotdtg.UserStatusOnline{}, true, false))
	assert.Equal(t, domain.Presence{}, convertUserStatus(&gotdtg.UserStatusOnline{}, false, true))
	assert.Equal(t, domain.Presence{}, convertUserStatus(nil, false, false))
}
