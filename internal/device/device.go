package device

import (
	"fmt"
	"math/rand"
	"strings"
)

// Device — Node.js DEVICE_POOL ရဲ့ 1:1 mapping
type Device struct {
	Model  string
	System string
	App    string
	Lang   string
	Weight int
}

// DevicePool — weight sum = 100
var DevicePool = []Device{
	// Samsung — 30%
	{Model: "SM-S918B", System: "SDK 34", App: "10.3.2", Lang: "en", Weight: 6},
	{Model: "SM-A546E", System: "SDK 33", App: "10.2.1", Lang: "en", Weight: 8},
	{Model: "SM-A145F", System: "SDK 33", App: "10.2.0", Lang: "en", Weight: 8},
	{Model: "SM-G991B", System: "SDK 33", App: "10.2.1", Lang: "en", Weight: 8},
	// Xiaomi — 25%
	{Model: "22101316G", System: "SDK 33", App: "10.2.1", Lang: "en", Weight: 7},
	{Model: "M2101K7AG", System: "SDK 31", App: "10.0.8", Lang: "en", Weight: 6},
	{Model: "2201117TG", System: "SDK 32", App: "10.1.5", Lang: "en", Weight: 6},
	{Model: "22071219CG", System: "SDK 33", App: "10.2.1", Lang: "en", Weight: 6},
	// OPPO — 15%
	{Model: "CPH2451", System: "SDK 33", App: "10.2.0", Lang: "en", Weight: 5},
	{Model: "CPH2477", System: "SDK 33", App: "10.2.0", Lang: "en", Weight: 5},
	{Model: "CPH2385", System: "SDK 32", App: "10.1.5", Lang: "en", Weight: 5},
	// Vivo — 10%
	{Model: "V2207", System: "SDK 33", App: "10.2.1", Lang: "en", Weight: 5},
	{Model: "V2130", System: "SDK 32", App: "10.1.0", Lang: "en", Weight: 5},
	// Realme — 8%
	{Model: "RMX3687", System: "SDK 33", App: "10.2.0", Lang: "en", Weight: 4},
	{Model: "RMX3511", System: "SDK 32", App: "10.1.5", Lang: "en", Weight: 4},
	// Huawei — 5%
	{Model: "ELS-NX9", System: "SDK 31", App: "10.0.8", Lang: "en", Weight: 5},
	// iPhone — 5%
	{Model: "iPhone 14 Pro", System: "iOS 17.2", App: "10.3.2", Lang: "en", Weight: 1},
	{Model: "iPhone 13", System: "iOS 16.7", App: "10.2.1", Lang: "en", Weight: 2},
	{Model: "iPhone 12", System: "iOS 15.8", App: "10.0.8", Lang: "en", Weight: 2},
}

// PickDevice — weight-based random selection
// Node.js pickDevice() ရဲ့ 1:1 equivalent
func PickDevice() Device {
	total := 0
	for _, d := range DevicePool {
		total += d.Weight
	}

	r := rand.Float64() * float64(total)
	for _, d := range DevicePool {
		r -= float64(d.Weight)
		if r <= 0 {
			return d
		}
	}
	return DevicePool[0]
}

// UserAgentFor — Node.js userAgentFor() ရဲ့ 1:1 equivalent
// iOS: Mozilla/5.0 (iPhone; CPU iPhone OS 17_2 like Mac OS X) AppleWebKit/605.1.15
// Android: Mozilla/5.0 (Linux; Android 34; SM-S918B) AppleWebKit/537.36
func UserAgentFor(d Device) string {
	if strings.HasPrefix(d.System, "iOS") {
		// "iOS 17.2" → "17_2"
		ver := strings.TrimPrefix(d.System, "iOS ")
		ver = strings.ReplaceAll(ver, ".", "_")
		return fmt.Sprintf(
			"Mozilla/5.0 (iPhone; CPU iPhone OS %s like Mac OS X) AppleWebKit/605.1.15",
			ver,
		)
	}
	// "SDK 34" → "34"
	androidVer := strings.TrimPrefix(d.System, "SDK ")
	return fmt.Sprintf(
		"Mozilla/5.0 (Linux; Android %s; %s) AppleWebKit/537.36",
		androidVer, d.Model,
	)
}

// PickWithUserAgent — convenience helper
func PickWithUserAgent() (Device, string) {
	d := PickDevice()
	return d, UserAgentFor(d)
}
