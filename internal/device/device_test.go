package device

import (
	"strings"
	"testing"
)

func TestPickDevice(t *testing.T) {
	// 1000 picks — distribution ကို စစ်
	counts := map[string]int{}
	for i := 0; i < 1000; i++ {
		d := PickDevice()
		counts[d.Model]++
	}

	// Samsung SM-A546E (weight 8%) → 50-120 ကြား ရနိုင်တယ်
	if counts["SM-A546E"] < 50 || counts["SM-A546E"] > 120 {
		t.Errorf("SM-A546E count = %d, want 50-120", counts["SM-A546E"])
	}

	// iPhone 14 Pro (weight 1%) → 0-25 ကြား
	if counts["iPhone 14 Pro"] > 25 {
		t.Errorf("iPhone 14 Pro count = %d, want <= 25", counts["iPhone 14 Pro"])
	}

	// Total = 1000
	total := 0
	for _, c := range counts {
		total += c
	}
	if total != 1000 {
		t.Errorf("total = %d, want 1000", total)
	}
}

func TestUserAgentFor(t *testing.T) {
	ios := Device{Model: "iPhone 14 Pro", System: "iOS 17.2"}
	ua := UserAgentFor(ios)
	if !strings.Contains(ua, "iPhone OS 17_2") {
		t.Errorf("iOS UA = %q, want 'iPhone OS 17_2'", ua)
	}

	android := Device{Model: "SM-S918B", System: "SDK 34"}
	ua = UserAgentFor(android)
	if !strings.Contains(ua, "Android 34; SM-S918B") {
		t.Errorf("Android UA = %q, want 'Android 34; SM-S918B'", ua)
	}
}
