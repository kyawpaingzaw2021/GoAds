package proxy

import (
	"context"
	"fmt"
	"time"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)

type MaintenanceResult struct {
	Total      int
	Alive      int
	Dead       int
	Removed    int
	Reassigned int
	MinLatency int
	MaxLatency int
	ElapsedSec float64
}

// RunMaintenance — full cycle: check all → remove dead → reassign accounts (batch DB)
func RunMaintenance(ctx context.Context, proxiesFile string, concurrency int, timeout time.Duration, onProgress func(done, total int)) (*MaintenanceResult, error) {
	start := time.Now()

	proxies := LoadProxies(proxiesFile)
	if len(proxies) == 0 {
		return nil, fmt.Errorf("proxy pool empty")
	}

	results := CheckAll(ctx, proxies, concurrency, timeout, onProgress)

	var aliveProxies []string
	var deadProxies []string
	updates := make([]db.ProxyLatencyUpdate, 0, len(results))
	alive, dead := 0, 0
	minLat, maxLat := 0, 0

	for _, r := range results {
		if r.Proxy == "" {
			continue
		}
		if r.OK {
			alive++
			aliveProxies = append(aliveProxies, r.Proxy)
			updates = append(updates, db.ProxyLatencyUpdate{Proxy: r.Proxy, Latency: r.Latency, Dead: false})
			if minLat == 0 || r.Latency < minLat {
				minLat = r.Latency
			}
			if r.Latency > maxLat {
				maxLat = r.Latency
			}
		} else {
			dead++
			deadProxies = append(deadProxies, r.Proxy)
		}
	}

	// ✅ Batch upsert (1 tx)
	if len(updates) > 0 {
		_ = db.UpsertProxyLatencies(updates)
	}

	// ✅ Remove dead from file + batch delete DB rows
	removed := 0
	if dead > 0 {
		if err := SaveProxies(proxiesFile, aliveProxies); err == nil {
			removed = dead
			_ = db.DeleteProxyLatencies(deadProxies)
		}
	}

	// Auto-reassign (lite accounts — no session strings)
	reassigned := 0
	if len(aliveProxies) > 0 {
		if accs, err := db.ListAccountsLite(); err == nil {
			for i, acc := range accs {
				p := aliveProxies[i%len(aliveProxies)]
				if err := db.UpdateAccountProxy(acc.Phone, p); err == nil {
					reassigned++
				}
			}
		}
	}

	_ = db.Audit("proxy_auto_maintenance", "system", map[string]any{
		"total":      len(proxies),
		"alive":      alive,
		"dead":       dead,
		"removed":    removed,
		"reassigned": reassigned,
	})

	return &MaintenanceResult{
		Total:      len(proxies),
		Alive:      alive,
		Dead:       dead,
		Removed:    removed,
		Reassigned: reassigned,
		MinLatency: minLat,
		MaxLatency: maxLat,
		ElapsedSec: time.Since(start).Seconds(),
	}, nil
}
