package db

import (
	"testing"
)

func setupDB(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	if err := Init(dir); err != nil {
		t.Fatalf("Init: %v", err)
	}
	t.Cleanup(func() { Close() })
}

func TestInitCreatesSchema(t *testing.T) {
	setupDB(t)

	tables := []string{
		"users", "accounts", "channels", "runs", "stats_daily",
		"proxy_latency", "audit_log", "behavior_profiles", "run_progress",
	}
	for _, tbl := range tables {
		var name string
		err := DB.QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?", tbl,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %q missing: %v", tbl, err)
		}
	}
}

func TestStaleRunsCleanup(t *testing.T) {
	dir := t.TempDir()
	if err := Init(dir); err != nil {
		t.Fatalf("Init: %v", err)
	}

	id, err := CreateRun("watch", "manual", "test", 10)
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	// Close and re-init — stale run should be marked failed
	Close()
	if err := Init(dir); err != nil {
		t.Fatalf("Init again: %v", err)
	}
	t.Cleanup(func() { Close() })

	r, err := GetRun(id)
	if err != nil {
		t.Fatalf("GetRun: %v", err)
	}
	if r.Status != "failed" {
		t.Errorf("status = %q, want 'failed'", r.Status)
	}
	if r.Error != "bot restarted" {
		t.Errorf("error = %q, want 'bot restarted'", r.Error)
	}
}

func TestUpsertProxyLatencies(t *testing.T) {
	setupDB(t)

	updates := []ProxyLatencyUpdate{
		{Proxy: "socks5://1.1.1.1:1080", Latency: 100, Dead: false},
		{Proxy: "socks5://2.2.2.2:1080", Latency: 500, Dead: false},
		{Proxy: "socks5://3.3.3.3:1080", Latency: 0, Dead: true},
	}
	if err := UpsertProxyLatencies(updates); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	pl, _ := GetProxyLatency("socks5://1.1.1.1:1080")
	if pl == nil || pl.LatencyMs != 100 || pl.IsDead {
		t.Errorf("1.1.1.1: %+v, want latency=100 dead=false", pl)
	}
	pl, _ = GetProxyLatency("socks5://3.3.3.3:1080")
	if pl == nil || !pl.IsDead {
		t.Errorf("3.3.3.3: %+v, want dead=true", pl)
	}

	// Update — overwrite
	updates2 := []ProxyLatencyUpdate{
		{Proxy: "socks5://1.1.1.1:1080", Latency: 200, Dead: false},
	}
	if err := UpsertProxyLatencies(updates2); err != nil {
		t.Fatalf("Upsert 2: %v", err)
	}
	pl, _ = GetProxyLatency("socks5://1.1.1.1:1080")
	if pl.LatencyMs != 200 {
		t.Errorf("updated latency = %d, want 200", pl.LatencyMs)
	}
}

func TestDeleteProxyLatencies(t *testing.T) {
	setupDB(t)

	_ = UpsertProxyLatencies([]ProxyLatencyUpdate{
		{Proxy: "socks5://1.1.1.1:1080", Latency: 100},
		{Proxy: "socks5://2.2.2.2:1080", Latency: 0, Dead: true},
	})

	if err := DeleteProxyLatencies([]string{"socks5://2.2.2.2:1080"}); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	pl, _ := GetProxyLatency("socks5://2.2.2.2:1080")
	if pl != nil {
		t.Errorf("expected nil after delete, got %+v", pl)
	}
	pl, _ = GetProxyLatency("socks5://1.1.1.1:1080")
	if pl == nil {
		t.Error("1.1.1.1 should still exist")
	}
}

func TestUpdateRunProgress(t *testing.T) {
	setupDB(t)

	id, err := CreateRun("watch", "manual", "test", 100)
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}
	if err := UpdateRunProgress(id, 42, 100); err != nil {
		t.Fatalf("Update: %v", err)
	}

	r, _ := GetRun(id)
	if r.DoneItems != 42 {
		t.Errorf("done = %d, want 42", r.DoneItems)
	}
	if r.TotalItems != 100 {
		t.Errorf("total = %d, want 100", r.TotalItems)
	}
}

func TestStatsAccumulate(t *testing.T) {
	setupDB(t)

	if err := UpdateStats("2026-12-21", "@test", "123", StatsDelta{
		Joined: 1, Views: 5, Reactions: 2, AdsViewed: 1, Clicks: 1,
	}); err != nil {
		t.Fatalf("UpdateStats 1: %v", err)
	}
	if err := UpdateStats("2026-12-21", "@test", "123", StatsDelta{
		Joined: 2, Views: 3, Reactions: 1,
	}); err != nil {
		t.Fatalf("UpdateStats 2: %v", err)
	}

	s, err := StatsAll()
	if err != nil {
		t.Fatalf("StatsAll: %v", err)
	}
	if s.Joined != 3 {
		t.Errorf("joined = %d, want 3", s.Joined)
	}
	if s.Views != 8 {
		t.Errorf("views = %d, want 8", s.Views)
	}
	if s.Reactions != 3 {
		t.Errorf("reactions = %d, want 3", s.Reactions)
	}
}
