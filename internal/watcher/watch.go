package watcher

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)

type WatchOptions struct {
	ActorID string
}

type Event struct {
	Type string
	Data map[string]any
}

var authErrKeywords = []string{
	"AUTH_KEY_UNREGISTERED",
	"SESSION_REVOKED",
	"USER_DEACTIVATED",
	"AUTH_KEY_DUPLICATED",
	"AUTH_KEY_INVALID",
	"NOT AUTHORIZED",
}

func isAuthErr(msg string) bool {
	up := strings.ToUpper(msg)
	for _, k := range authErrKeywords {
		if strings.Contains(up, k) {
			return true
		}
	}
	return false
}

func isFloodWait(msg string) bool {
	// Catches: FLOOD_WAIT_X, FLOOD_PREMIUM_WAIT_X, FLOOD_TEST_PHONE_WAIT_X
	return strings.Contains(strings.ToUpper(msg), "FLOOD")
}

func isTimeoutErr(msg string) bool {
	m := strings.ToLower(msg)
	return strings.Contains(m, "deadline exceeded") ||
		strings.Contains(m, "timeout") ||
		strings.Contains(m, "i/o timeout")
}

// accountTimeout — dynamic per-account budget based on postCount
func accountTimeout(cfg *config.Config) time.Duration {
	postCount := cfg.Limits.PostCount
	if postCount < 1 {
		postCount = 10
	}
	sec := 90 + postCount*6
	if sec < 120 {
		sec = 120
	}
	if sec > 240 {
		sec = 240
	}
	return time.Duration(sec) * time.Second
}

// Watch — full ads watcher: join, view, react, ads, clicks.
func Watch(ctx context.Context, opts WatchOptions, emit func(Event)) error {
	startTime := time.Now()

	allAccounts, err := db.ListAccountsLite()
	if err != nil {
		return fmt.Errorf("list accounts: %w", err)
	}

	// Filter dead accounts
	var accounts []*db.Account
	for _, a := range allAccounts {
		if a.Status != "dead" {
			accounts = append(accounts, a)
		}
	}
	total := len(accounts)
	if total == 0 {
		return fmt.Errorf("active account မရှိပါ (all dead? run dead check)")
	}

	cfg := config.Get()
	concurrency := cfg.Batch.Concurrency
	if concurrency < 1 {
		concurrency = 15
	}

	allProfiles, _ := db.ListBehaviorProfiles()
	perAccountTimeout := accountTimeout(cfg)

	emit(Event{Type: "start", Data: map[string]any{
		"total":       total,
		"concurrency": concurrency,
	}})

	type result struct {
		phone   string
		success bool
		err     error
		ops     Operations
	}

	results := make(chan result, total)
	sem := make(chan struct{}, concurrency)

	var wg sync.WaitGroup
	for _, acc := range accounts {
		wg.Add(1)
		go func(a *db.Account) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					log.Printf("watcher panic (%s): %v", a.Phone, r)
					results <- result{phone: a.Phone, success: false, err: fmt.Errorf("panic: %v", r)}
				}
			}()

			select {
			case <-ctx.Done():
				results <- result{phone: a.Phone, success: false, err: ctx.Err()}
				return
			case sem <- struct{}{}:
			}
			defer func() { <-sem }()

			checkCtx, cancel := context.WithTimeout(ctx, perAccountTimeout)
			defer cancel()

			ops, err := watchAccount(checkCtx, a, cfg, allProfiles)
			if err != nil {
				results <- result{phone: a.Phone, success: false, err: err}
				return
			}
			results <- result{phone: a.Phone, success: true, ops: ops}
		}(acc)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	done, successCount, failedCount := 0, 0, 0
	var totalOps Operations

	for r := range results {
		done++
		if r.success {
			successCount++
			db.RecordSuccess(r.phone)
			totalOps.Joined += r.ops.Joined
			totalOps.Views += r.ops.Views
			totalOps.Reactions += r.ops.Reactions
			totalOps.AdsViewed += r.ops.AdsViewed
			totalOps.Clicks += r.ops.Clicks
			totalOps.AdsJoined += r.ops.AdsJoined
			totalOps.Shares += r.ops.Shares
		} else {
			failedCount++
			errMsg := "unknown"
			if r.err != nil {
				errMsg = r.err.Error()
			}

			switch {
			case isAuthErr(errMsg):
				// Auth dead → penalty + mark dead
				db.RecordFail(r.phone, errMsg)
				db.MarkDead(r.phone)
			case isFloodWait(errMsg):
				// Flood wait → no penalty (skip health drop)
				log.Printf("flood wait (%s): %s", r.phone, errMsg)
			case isTimeoutErr(errMsg):
				// Timeout (slow proxy) → no penalty
				log.Printf("timeout (%s)", r.phone)
			default:
				db.RecordFail(r.phone, errMsg)
			}
		}

		emit(Event{Type: "progress", Data: map[string]any{
			"done":      done,
			"total":     total,
			"success":   successCount,
			"failed":    failedCount,
			"joined":    totalOps.Joined,
			"views":     totalOps.Views,
			"reactions": totalOps.Reactions,
			"adsViewed": totalOps.AdsViewed,
			"clicks":    totalOps.Clicks,
			"adsJoined": totalOps.AdsJoined,
			"shares":    totalOps.Shares,
		}})
	}

	emit(Event{Type: "done", Data: map[string]any{
		"total":      total,
		"success":    successCount,
		"failed":     failedCount,
		"elapsedSec": time.Since(startTime).Seconds(),
		"joined":     totalOps.Joined,
		"views":      totalOps.Views,
		"reactions":  totalOps.Reactions,
		"adsViewed":  totalOps.AdsViewed,
		"clicks":     totalOps.Clicks,
		"adsJoined":  totalOps.AdsJoined,
	}})

	log.Printf("watcher: done — success=%d failed=%d joined=%d views=%d shares=%d clicks=%d elapsed=%v",
		successCount, failedCount, totalOps.Joined, totalOps.Views, totalOps.Shares, totalOps.Clicks, time.Since(startTime))
	return nil
}
