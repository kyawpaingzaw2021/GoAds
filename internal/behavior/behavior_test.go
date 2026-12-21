package behavior

import (
	"math/rand"
	"testing"
	"time"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)

func TestProfilesCount(t *testing.T) {
	if len(profiles) != 10 {
		t.Errorf("profiles count = %d, want 10", len(profiles))
	}
	// Check all names exist
	names := map[string]bool{}
	for _, p := range profiles {
		names[p.Name] = true
	}
	for _, want := range []string{
		"fast_scroller", "cautious_reader", "reactor", "clicker", "browser",
		"morning_casual", "evening_active", "night_owl", "weekend_heavy", "ghost",
	} {
		if !names[want] {
			t.Errorf("profile %q missing", want)
		}
	}
}

func TestApplyWarmup(t *testing.T) {
	original := profiles[0] // fast_scroller
	warmed := ApplyWarmup(original)
	if warmed.DelayMs.Mean != original.DelayMs.Mean*2.5 {
		t.Errorf("warmup delay.mean = %v, want %v", warmed.DelayMs.Mean, original.DelayMs.Mean*2.5)
	}
	if warmed.ReactionProbability != original.ReactionProbability*0.4 {
		t.Errorf("warmup reaction = %v, want %v", warmed.ReactionProbability, original.ReactionProbability*0.4)
	}
}

func TestSampleDelay(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	dr := DelayRange{Mean: 1000, Std: 200, Min: 500, Max: 2000}
	for i := 0; i < 100; i++ {
		d := SampleDelay(r, dr)
		ms := d.Milliseconds()
		if ms < 500 || ms > 2000 {
			t.Errorf("sample out of range: %dms", ms)
		}
	}
}

func TestShouldReact(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	p := profiles[0] // fast_scroller, 0.30 probability
	count := 0
	for i := 0; i < 10000; i++ {
		if ShouldReact(r, p) {
			count++
		}
	}
	// 10000 * 0.30 = 3000, allow ±5%
	if count < 2850 || count > 3150 {
		t.Errorf("react count = %d, want ~3000", count)
	}
}

func TestPickProfileForAccount(t *testing.T) {
	// DB init (temp)
	if err := db.Init("/tmp/tgads-behavior-test"); err != nil {
		t.Fatalf("db init: %v", err)
	}
	defer db.Close()

	// Seed
	if err := Seed(); err != nil {
		t.Fatalf("seed: %v", err)
	}
	all, err := db.ListBehaviorProfiles()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(all) != 10 {
		t.Errorf("seeded profiles = %d, want 10", len(all))
	}

	// Case 1: new account (< 7 days) → warmup
	newAcc := &db.Account{
		Phone:           "+9591111111",
		WarmupStartedAt: time.Now().UnixMilli() - 3*86400000, // 3 days ago
		HealthScore:     100,
	}
	p1 := PickProfileForAccount(newAcc, all)
	// Warmup = fast_scroller × 2.5 delay
	if p1.DelayMs.Mean != 900*2.5 {
		t.Errorf("new acc delay = %v, want 2250", p1.DelayMs.Mean)
	}

	// Case 2: mature account (> 30 days, health > 80) → reactor/clicker/evening_active
	matureAcc := &db.Account{
		Phone:           "+9592222222",
		WarmupStartedAt: time.Now().UnixMilli() - 60*86400000, // 60 days ago
		HealthScore:     95,
	}
	p2 := PickProfileForAccount(matureAcc, all)
	good := map[string]bool{"reactor": true, "clicker": true, "evening_active": true}
	if !good[p2.Name] {
		t.Errorf("mature acc profile = %q, want reactor/clicker/evening_active", p2.Name)
	}

	// Case 3: normal account (age 15 days, health 50) → general pool
	normalAcc := &db.Account{
		Phone:           "+9593333333",
		WarmupStartedAt: time.Now().UnixMilli() - 15*86400000,
		HealthScore:     50,
	}
	p3 := PickProfileForAccount(normalAcc, all)
	if p3.Name == "ghost" || p3.Name == "fast_scroller" {
		t.Errorf("normal acc profile = %q, want non-ghost non-warmup", p3.Name)
	}
}

func TestIsActiveHour(t *testing.T) {
	// clicker active hours: 9,10,11,14,15,16,20,21
	p := profiles[3] // clicker
	if !IsActiveHour(p, 9) {
		t.Error("clicker should be active at hour 9")
	}
	if IsActiveHour(p, 3) {
		t.Error("clicker should NOT be active at hour 3")
	}
}
