package db

import "time"

// ═══════════════════════════════════════════════════════════
// Stats batch writer
// ═══════════════════════════════════════════════════════════

type statsKey struct {
	date    string
	channel string
	owner   string
}

type statsItem struct {
	key   statsKey
	delta StatsDelta
}

var statsCh chan statsItem

// QueueStats — non-blocking enqueue (fallback: direct write if queue nil/full)
func QueueStats(date, channel, owner string, d StatsDelta) {
	if statsCh == nil {
		_ = UpdateStats(date, channel, owner, d)
		return
	}
	select {
	case statsCh <- statsItem{statsKey{date, channel, owner}, d}:
	default:
		_ = UpdateStats(date, channel, owner, d)
	}
}

func statsLoop() {
	const flushInterval = 5 * time.Second
	const maxKeys = 2000

	pending := make(map[statsKey]StatsDelta)

	flush := func() {
		if len(pending) == 0 || DB == nil {
			return
		}
		tx, err := DB.Begin()
		if err != nil {
			return
		}
		stmt, err := tx.Prepare(`INSERT INTO stats_daily
			(date, channel, owner_id, joined, views, reactions, ads_viewed, clicks, ads_joined, shares)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(date, channel, owner_id) DO UPDATE SET
				joined     = joined     + excluded.joined,
				views      = views      + excluded.views,
				reactions  = reactions  + excluded.reactions,
				ads_viewed = ads_viewed + excluded.ads_viewed,
				clicks     = clicks     + excluded.clicks,
				ads_joined = ads_joined + excluded.ads_joined,
				shares     = shares     + excluded.shares`)
		if err != nil {
			_ = tx.Rollback()
			return
		}
		for k, d := range pending {
			_, _ = stmt.Exec(k.date, k.channel, k.owner,
				d.Joined, d.Views, d.Reactions,
				d.AdsViewed, d.Clicks, d.AdsJoined, d.Shares)
		}
		_ = stmt.Close()
		if err := tx.Commit(); err == nil {
			for k := range pending {
				delete(pending, k)
			}
		}
	}

	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case it := <-statsCh:
			k := it.key
			d := pending[k]
			d.Joined += it.delta.Joined
			d.Views += it.delta.Views
			d.Reactions += it.delta.Reactions
			d.AdsViewed += it.delta.AdsViewed
			d.Clicks += it.delta.Clicks
			d.AdsJoined += it.delta.AdsJoined
			d.Shares += it.delta.Shares
			pending[k] = d
			if len(pending) >= maxKeys {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

// ═══════════════════════════════════════════════════════════
// Proxy latency batch
// ═══════════════════════════════════════════════════════════

type ProxyLatencyUpdate struct {
	Proxy   string
	Latency int
	Dead    bool
}

// UpsertProxyLatencies — one transaction for N proxies
func UpsertProxyLatencies(updates []ProxyLatencyUpdate) error {
	if DB == nil || len(updates) == 0 {
		return nil
	}
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`INSERT INTO proxy_latency (proxy, latency_ms, is_dead, checked_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(proxy) DO UPDATE SET
			latency_ms = excluded.latency_ms,
			is_dead = excluded.is_dead,
			checked_at = excluded.checked_at`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	now := time.Now().UnixMilli()
	for _, u := range updates {
		if u.Proxy == "" {
			continue
		}
		dead := 0
		if u.Dead {
			dead = 1
		}
		_, _ = stmt.Exec(u.Proxy, u.Latency, dead, now)
	}
	_ = stmt.Close()
	return tx.Commit()
}

// DeleteProxyLatencies — one transaction for N dead proxies
func DeleteProxyLatencies(proxies []string) error {
	if DB == nil || len(proxies) == 0 {
		return nil
	}
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(`DELETE FROM proxy_latency WHERE proxy = ?`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	for _, p := range proxies {
		if p == "" {
			continue
		}
		_, _ = stmt.Exec(p)
	}
	_ = stmt.Close()
	return tx.Commit()
}

// ═══════════════════════════════════════════════════════════
// Run progress
// ═══════════════════════════════════════════════════════════

func UpdateRunProgress(id int64, done, total int) error {
	_, err := DB.Exec(`UPDATE runs SET done_items = ?, total_items = ? WHERE id = ?`, done, total, id)
	return err
}

// ═══════════════════════════════════════════════════════════
// Retention cleanup (daily)
// ═══════════════════════════════════════════════════════════

func cleanupLoop() {
	cleanupOnce()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		cleanupOnce()
	}
}

func cleanupOnce() {
	if DB == nil {
		return
	}
	now := time.Now().UnixMilli()
	cut30 := now - 30*24*3600*1000
	cut7 := now - 7*24*3600*1000

	_, _ = DB.Exec(`DELETE FROM runs WHERE status IN ('completed','failed','stopped') AND started_at < ?`, cut30)
	_, _ = DB.Exec(`DELETE FROM audit_log WHERE ts < ?`, cut30)
	_, _ = DB.Exec(`DELETE FROM run_progress WHERE updated_at < ?`, cut7)
	_, _ = DB.Exec(`PRAGMA optimize`)
}
