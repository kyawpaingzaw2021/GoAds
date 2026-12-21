package proxy

import (
	"math/rand"
	"sync"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)

// ═══════════════════════════════════════════════════════════
// Latency Tiers — 1000 accounts performance အတွက်
// ═══════════════════════════════════════════════════════════

type Tier struct {
	Name       string
	MaxLatency int // ms (inclusive)
	Weight     int // pick probability %
}

var Tiers = []Tier{
	{Name: "fast", MaxLatency: 200, Weight: 80},
	{Name: "medium", MaxLatency: 500, Weight: 18},
	{Name: "slow", MaxLatency: 1500, Weight: 2},
}

// TierPool — categorized proxies
type TierPool struct {
	Fast   []string
	Medium []string
	Slow   []string
	Dead   []string
	Other  []string // latency > 1500 or unknown
}

// BuildTierPool — load proxies + DB latency ကို ပေါင်းပြီး categorize
func BuildTierPool(proxiesFile string) *TierPool {
	all := LoadProxies(proxiesFile)
	pool := &TierPool{}

	// Load all latencies from DB
	latencies := map[string]int{}
	deadSet := map[string]bool{}
	if db.DB != nil {
		rows, err := db.DB.Query(`SELECT proxy, latency_ms, is_dead FROM proxy_latency`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var p string
				var lat int
				var dead int
				if rows.Scan(&p, &lat, &dead) == nil {
					latencies[p] = lat
					if dead != 0 {
						deadSet[p] = true
					}
				}
			}
		}
	}

	for _, p := range all {
		if deadSet[p] {
			pool.Dead = append(pool.Dead, p)
			continue
		}
		lat, has := latencies[p]
		if !has {
			pool.Other = append(pool.Other, p)
			continue
		}
		switch {
		case lat <= 200:
			pool.Fast = append(pool.Fast, p)
		case lat <= 500:
			pool.Medium = append(pool.Medium, p)
		case lat <= 1500:
			pool.Slow = append(pool.Slow, p)
		default:
			pool.Other = append(pool.Other, p)
		}
	}
	return pool
}

// Pick — weighted selection: 80% fast, 18% medium, 2% slow
// Dead proxies ကို ဘယ်တော့မှ မရွေးဘူး
// Unknown latency ("other") → random (fallback)
func (p *TierPool) Pick(exclude []string) (string, bool) {
	excludeSet := map[string]bool{}
	for _, e := range exclude {
		excludeSet[e] = true
	}

	filter := func(list []string) []string {
		var out []string
		for _, x := range list {
			if !excludeSet[x] {
				out = append(out, x)
			}
		}
		return out
	}

	fast := filter(p.Fast)
	med := filter(p.Medium)
	slow := filter(p.Slow)
	other := filter(p.Other)

	// Tier pick: weighted random
	total := 0
	type candidate struct {
		list   []string
		weight int
	}
	var cands []candidate
	if len(fast) > 0 {
		cands = append(cands, candidate{fast, 80})
		total += 80
	}
	if len(med) > 0 {
		cands = append(cands, candidate{med, 18})
		total += 18
	}
	if len(slow) > 0 {
		cands = append(cands, candidate{slow, 2})
		total += 2
	}

	if total > 0 {
		r := rand.Intn(total)
		for _, c := range cands {
			r -= c.weight
			if r < 0 {
				return c.list[rand.Intn(len(c.list))], true
			}
		}
	}

	// Fallback: any other
	if len(other) > 0 {
		return other[rand.Intn(len(other))], true
	}
	return "", false
}

// PickTier — specific tier ကို force pick (testing / debug)
func (p *TierPool) PickTier(tier string) (string, bool) {
	var list []string
	switch tier {
	case "fast":
		list = p.Fast
	case "medium":
		list = p.Medium
	case "slow":
		list = p.Slow
	default:
		return "", false
	}
	if len(list) == 0 {
		return "", false
	}
	return list[rand.Intn(len(list))], true
}

// Summary — tier counts
func (p *TierPool) Summary() string {
	return "fast=" + itoa(len(p.Fast)) +
		" medium=" + itoa(len(p.Medium)) +
		" slow=" + itoa(len(p.Slow)) +
		" dead=" + itoa(len(p.Dead)) +
		" other=" + itoa(len(p.Other))
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := 20
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// ═══════════════════════════════════════════════════════════
// Latency storage — DB + JSON file (Node.js proxy_latency.json equivalent)
// ═══════════════════════════════════════════════════════════

type LatencyEntry struct {
	Latency   int   `json:"latency"`
	CheckedAt int64 `json:"checkedAt"`
	Dead      bool  `json:"dead"`
}

var (
	latencyMu sync.RWMutex
)

// SetLatency — DB + memory (JSON file ကို မသိမ်းတော့ဘူး — DB က primary)
func SetLatency(proxy string, latency int, dead bool) error {
	if db.DB == nil {
		return nil
	}
	return db.SetProxyLatency(proxy, latency, dead)
}

// IsDead — DB ကနေ စစ်
func IsDead(proxy string) bool {
	if db.DB == nil {
		return false
	}
	pl, err := db.GetProxyLatency(proxy)
	if err != nil || pl == nil {
		return false
	}
	return pl.IsDead
}

// ═══════════════════════════════════════════════════════════
// RandomProxy — Node.js randomProxy() equivalent (basic, no tier)
// ═══════════════════════════════════════════════════════════

func RandomProxy(proxiesFile string, exclude []string) string {
	list := LoadProxies(proxiesFile)
	excludeSet := map[string]bool{}
	for _, e := range exclude {
		excludeSet[e] = true
	}
	var filtered []string
	for _, p := range list {
		if !excludeSet[p] {
			filtered = append(filtered, p)
		}
	}
	if len(filtered) == 0 {
		return ""
	}
	return filtered[rand.Intn(len(filtered))]
}

// PickByIndex — round-robin (Node.js pickProxyByIndex)
func PickByIndex(proxiesFile string, index int) string {
	list := LoadProxies(proxiesFile)
	if len(list) == 0 {
		return ""
	}
	return list[index%len(list)]
}
