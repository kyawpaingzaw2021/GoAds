package proxy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)

func TestSanitize(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		// HTTP reject
		{"http://1.2.3.4:8080", ""},
		{"https://1.2.3.4:8080", ""},

		// Valid SOCKS
		{"socks5://1.2.3.4:1080", "socks5://1.2.3.4:1080"},
		{"socks5h://user:pass@1.2.3.4:1080", "socks5h://user:pass@1.2.3.4:1080"},
		{"socks4://1.2.3.4:1080", "socks4://1.2.3.4:1080"},

		// Plain ip:port → auto socks5://
		{"1.2.3.4:1080", "socks5://1.2.3.4:1080"},

		// CSV: ip,port,user,pass
		{"1.2.3.4,1080,user,pass", "socks5://user:pass@1.2.3.4:1080"},

		// CSV: ip,port
		{"1.2.3.4,1080", "socks5://1.2.3.4:1080"},

		// Colon: ip:port:user:pass
		{"1.2.3.4:1080:user:pass", "socks5://user:pass@1.2.3.4:1080"},

		// Invalid port
		{"socks5://1.2.3.4:99999", ""},
		{"socks5://1.2.3.4:0", ""},

		// Comment
		{"# comment", ""},
		{"", ""},

		// Unknown protocol
		{"ftp://1.2.3.4:1080", ""},
	}
	for _, c := range cases {
		got := Sanitize(c.in)
		if got != c.want {
			t.Errorf("Sanitize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestLoadSaveAddBulk(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "proxies.txt")

	// Add bulk
	text := `socks5://user1:pass1@1.2.3.4:1080
socks5://user2:pass2@5.6.7.8:1080
http://9.9.9.9:8080
1.2.3.4:1080
`
	res := AddBulk(file, text)
	// valid: 3 (first 2 + plain), rejected: 1 (http)
	if res.Added != 3 {
		t.Errorf("added = %d, want 3", res.Added)
	}
	if res.Rejected != 1 {
		t.Errorf("rejected = %d, want 1", res.Rejected)
	}
	if res.Total != 3 {
		t.Errorf("total = %d, want 3", res.Total)
	}

	// Re-add — should be no duplicates
	res2 := AddBulk(file, text)
	if res2.Added != 0 {
		t.Errorf("re-add added = %d, want 0", res2.Added)
	}

	// Verify file
	data, _ := os.ReadFile(file)
	if len(data) == 0 {
		t.Error("proxies file is empty")
	}
}

func TestTierPick(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "proxies.txt")
	dataDir := filepath.Join(dir, "data")
	os.MkdirAll(dataDir, 0o755)

	// DB init
	if err := db.Init(dataDir); err != nil {
		t.Fatalf("db init: %v", err)
	}
	defer db.Close()

	// Write proxies
	proxies := []string{
		"socks5://1.1.1.1:1080", // fast (100ms)
		"socks5://2.2.2.2:1080", // fast (150ms)
		"socks5://3.3.3.3:1080", // medium (350ms)
		"socks5://4.4.4.4:1080", // slow (1000ms)
		"socks5://5.5.5.5:1080", // dead
	}
	SaveProxies(file, proxies)

	// Set latencies
	SetLatency("socks5://1.1.1.1:1080", 100, false)
	SetLatency("socks5://2.2.2.2:1080", 150, false)
	SetLatency("socks5://3.3.3.3:1080", 350, false)
	SetLatency("socks5://4.4.4.4:1080", 1000, false)
	SetLatency("socks5://5.5.5.5:1080", 0, true)

	pool := BuildTierPool(file)
	if len(pool.Fast) != 2 {
		t.Errorf("fast = %d, want 2", len(pool.Fast))
	}
	if len(pool.Medium) != 1 {
		t.Errorf("medium = %d, want 1", len(pool.Medium))
	}
	if len(pool.Slow) != 1 {
		t.Errorf("slow = %d, want 1", len(pool.Slow))
	}
	if len(pool.Dead) != 1 {
		t.Errorf("dead = %d, want 1", len(pool.Dead))
	}

	// Pick 100 times — fast should dominate
	fastCount := 0
	for i := 0; i < 100; i++ {
		p, ok := pool.Pick(nil)
		if !ok {
			t.Fatal("pick failed")
		}
		if p == "socks5://5.5.5.5:1080" {
			t.Error("picked dead proxy!")
		}
		if p == "socks5://1.1.1.1:1080" || p == "socks5://2.2.2.2:1080" {
			fastCount++
		}
	}
	// ~80% fast = 80 ± 15
	if fastCount < 65 || fastCount > 95 {
		t.Errorf("fast pick = %d/100, want ~80", fastCount)
	}
}
