package watcher

import (
	"testing"
	"time"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
)

func TestIsAuthErr(t *testing.T) {
	cases := []struct {
		msg  string
		want bool
	}{
		{"AUTH_KEY_UNREGISTERED", true},
		{"auth_key_unregistered", true},
		{"SESSION_REVOKED", true},
		{"USER_DEACTIVATED", true},
		{"AUTH_KEY_DUPLICATED", true},
		{"AUTH_KEY_INVALID", true},
		{"NOT AUTHORIZED", true},
		{"not authorized", true},
		{"connection reset by peer", false},
		{"timeout", false},
		{"FLOOD_WAIT_30", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isAuthErr(c.msg); got != c.want {
			t.Errorf("isAuthErr(%q) = %v, want %v", c.msg, got, c.want)
		}
	}
}

func TestIsFloodWait(t *testing.T) {
	cases := []struct {
		msg  string
		want bool
	}{
		{"FLOOD_WAIT_30", true},
		{"FLOOD_WAIT_120", true},
		{"FLOOD_PREMIUM_WAIT_30", true},
		{"FLOOD_TEST_PHONE_WAIT_30", true},
		{"flood_wait_5", true},
		{"timeout", false},
		{"connection reset", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isFloodWait(c.msg); got != c.want {
			t.Errorf("isFloodWait(%q) = %v, want %v", c.msg, got, c.want)
		}
	}
}

func TestIsTimeoutErr(t *testing.T) {
	cases := []struct {
		msg  string
		want bool
	}{
		{"context deadline exceeded", true},
		{"i/o timeout", true},
		{"read timeout", true},
		{"TIMEOUT", true},
		{"connection reset", false},
		{"", false},
	}
	for _, c := range cases {
		if got := isTimeoutErr(c.msg); got != c.want {
			t.Errorf("isTimeoutErr(%q) = %v, want %v", c.msg, got, c.want)
		}
	}
}

func TestAccountTimeout(t *testing.T) {
	cases := []struct {
		postCount int
		want      time.Duration
	}{
		{0, 150 * time.Second},  // 0 → default 10 → 90+60=150
		{5, 120 * time.Second},  // 90+30=120
		{10, 150 * time.Second}, // 90+60=150
		{20, 210 * time.Second}, // 90+120=210
		{30, 240 * time.Second}, // 90+180=270 → cap 240
		{100, 240 * time.Second}, // 90+600 → cap 240
	}
	for _, c := range cases {
		cfg := &config.Config{}
		cfg.Limits.PostCount = c.postCount
		got := accountTimeout(cfg)
		if got != c.want {
			t.Errorf("postCount=%d → %v, want %v", c.postCount, got, c.want)
		}
	}
}

func TestStatsAccumulator(t *testing.T) {
	acc := newStatsAccumulator("123")
	if acc.date == "" {
		t.Error("date should be set")
	}
	if acc.ownerID != "123" {
		t.Errorf("ownerID = %q, want 123", acc.ownerID)
	}

	// Empty owner → "unassigned"
	acc2 := newStatsAccumulator("")
	if acc2.ownerID != "unassigned" {
		t.Errorf("ownerID = %q, want 'unassigned'", acc2.ownerID)
	}

	// get creates + returns pointer to same entry
	d1 := acc.get("@channel1")
	d1.Joined = 5
	d2 := acc.get("@channel1")
	if d2.Joined != 5 {
		t.Error("get should return same pointer")
	}

	// Different channels are separate
	d3 := acc.get("@channel2")
	if d3.Joined != 0 {
		t.Error("channel2 should start at 0")
	}
}
