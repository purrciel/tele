package domain_test

import (
	"testing"
	"time"

	"github.com/sorokin-vladimir/tele/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestPresenceFormat(t *testing.T) {
	loc := time.FixedZone("UTC+5", 5*3600)
	now := time.Date(2026, time.December, 24, 16, 30, 0, 0, loc)

	assert.Equal(t, "", (domain.Presence{}).Format(now))
	assert.Equal(t, "online", domain.Presence{Kind: domain.PresenceOnline}.Format(now))
	assert.Equal(t, "last seen recently", domain.Presence{Kind: domain.PresenceRecently}.Format(now))
	assert.Equal(t, "last seen within a week", domain.Presence{Kind: domain.PresenceLastWeek}.Format(now))
	assert.Equal(t, "last seen within a month", domain.Presence{Kind: domain.PresenceLastMonth}.Format(now))
	assert.Equal(t, "last seen a long time ago", domain.Presence{Kind: domain.PresenceLongAgo}.Format(now))

	assert.Equal(t, "last seen just now", domain.Presence{
		Kind: domain.PresenceOffline, LastSeen: now.Add(-20 * time.Second),
	}.Format(now))
	assert.Equal(t, "last seen 12m ago", domain.Presence{
		Kind: domain.PresenceOffline, LastSeen: now.Add(-12 * time.Minute),
	}.Format(now))
	assert.Equal(t, "last seen today at 14:15", domain.Presence{
		Kind: domain.PresenceOffline, LastSeen: time.Date(2026, time.December, 24, 14, 15, 0, 0, loc),
	}.Format(now))
	assert.Equal(t, "last seen yesterday at 21:05", domain.Presence{
		Kind: domain.PresenceOffline, LastSeen: time.Date(2026, time.December, 23, 21, 5, 0, 0, loc),
	}.Format(now))
	assert.Equal(t, "last seen Nov 10", domain.Presence{
		Kind: domain.PresenceOffline, LastSeen: time.Date(2026, time.November, 10, 10, 0, 0, 0, loc),
	}.Format(now))
	assert.Equal(t, "last seen Dec 20, 2025", domain.Presence{
		Kind: domain.PresenceOffline, LastSeen: time.Date(2025, time.December, 20, 10, 0, 0, 0, loc),
	}.Format(now))
}
