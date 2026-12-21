package behavior

import (
	"encoding/json"
	"math"
	"math/rand"
	"time"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)

// ═══════════════════════════════════════════════════════════
// Profile structs — JSON tags ကို Node.js field names နဲ့ တူတူ
// ═══════════════════════════════════════════════════════════

type DelayRange struct {
	Mean float64 `json:"mean"`
	Std  float64 `json:"std"`
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
}

type ReadDepth struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

type Profile struct {
	Name                     string     `json:"name"`
	ActiveHours              []int      `json:"activeHours"`
	DelayMs                  DelayRange `json:"delayMs"`
	ViewDelayMs              DelayRange `json:"viewDelayMs"`
	ReactionProbability      float64    `json:"reactionProbability"`
	PreferredReactions       []string   `json:"preferredReactions"`
	ReadDepth                ReadDepth  `json:"readDepth"`
	SkipProbability          float64    `json:"skipProbability"`
	AdClickProbability       float64    `json:"adClickProbability"`
	AdJoinBotProbability     float64    `json:"adJoinBotProbability"`
	AdJoinChannelProbability float64    `json:"adJoinChannelProbability"`
	Burstiness               float64    `json:"burstiness"`
	SessionStartJitterMs     [2]int     `json:"sessionStartJitterMs"`
}

// ═══════════════════════════════════════════════════════════
// 10 Profiles — Node.js PROFILES ရဲ့ 1:1 mapping
// ═══════════════════════════════════════════════════════════

var profiles = []Profile{
	{
		Name:        "fast_scroller",
		ActiveHours: []int{7, 8, 9, 10, 12, 13, 14, 19, 20, 21, 22, 23},
		DelayMs:     DelayRange{900, 250, 400, 2200},
		ViewDelayMs: DelayRange{1100, 300, 500, 2500},
		ReactionProbability: 0.30, PreferredReactions: []string{"👍", "🔥"},
		ReadDepth: ReadDepth{1, 3}, SkipProbability: 0.06,
		AdClickProbability: 0.65, AdJoinBotProbability: 0.80, AdJoinChannelProbability: 0.30,
		Burstiness: 0.5, SessionStartJitterMs: [2]int{0, 90000},
	},
	{
		Name:        "cautious_reader",
		ActiveHours: []int{8, 9, 13, 14, 20, 21},
		DelayMs:     DelayRange{2800, 800, 1500, 6000},
		ViewDelayMs: DelayRange{3200, 900, 1800, 8000},
		ReactionProbability: 0.70, PreferredReactions: []string{"👍", "❤️", "💯"},
		ReadDepth: ReadDepth{3, 6}, SkipProbability: 0.02,
		AdClickProbability: 0.55, AdJoinBotProbability: 0.85, AdJoinChannelProbability: 0.45,
		Burstiness: 0.2, SessionStartJitterMs: [2]int{0, 60000},
	},
	{
		Name:        "reactor",
		ActiveHours: []int{7, 8, 12, 13, 18, 19, 20, 21, 22, 23},
		DelayMs:     DelayRange{1400, 400, 700, 3500},
		ViewDelayMs: DelayRange{1600, 500, 800, 4000},
		ReactionProbability: 0.90, PreferredReactions: []string{"❤️", "🔥", "🎉", "👏"},
		ReadDepth: ReadDepth{2, 5}, SkipProbability: 0.03,
		AdClickProbability: 0.50, AdJoinBotProbability: 0.75, AdJoinChannelProbability: 0.55,
		Burstiness: 0.4, SessionStartJitterMs: [2]int{0, 45000},
	},
	{
		Name:        "clicker",
		ActiveHours: []int{9, 10, 11, 14, 15, 16, 20, 21},
		DelayMs:     DelayRange{1600, 500, 800, 4000},
		ViewDelayMs: DelayRange{1800, 500, 1000, 4500},
		ReactionProbability: 0.40, PreferredReactions: []string{"👍", "🔥"},
		ReadDepth: ReadDepth{2, 4}, SkipProbability: 0.04,
		AdClickProbability: 0.92, AdJoinBotProbability: 0.95, AdJoinChannelProbability: 0.60,
		Burstiness: 0.3, SessionStartJitterMs: [2]int{0, 60000},
	},
	{
		Name:        "browser",
		ActiveHours: []int{8, 9, 10, 13, 14, 15, 20, 21, 22},
		DelayMs:     DelayRange{3200, 900, 1800, 7000},
		ViewDelayMs: DelayRange{3800, 1000, 2000, 9000},
		ReactionProbability: 0.55, PreferredReactions: []string{"👍", "❤️"},
		ReadDepth: ReadDepth{4, 8}, SkipProbability: 0.01,
		AdClickProbability: 0.40, AdJoinBotProbability: 0.70, AdJoinChannelProbability: 0.25,
		Burstiness: 0.15, SessionStartJitterMs: [2]int{0, 120000},
	},
	{
		Name:        "morning_casual",
		ActiveHours: []int{7, 8, 9, 12, 13, 20, 21, 22},
		DelayMs:     DelayRange{1800, 500, 800, 4000},
		ViewDelayMs: DelayRange{2200, 600, 1000, 5000},
		ReactionProbability: 0.62, PreferredReactions: []string{"👍", "❤️", "💯"},
		ReadDepth: ReadDepth{2, 5}, SkipProbability: 0.04,
		AdClickProbability: 0.71, AdJoinBotProbability: 0.88, AdJoinChannelProbability: 0.34,
		Burstiness: 0.3, SessionStartJitterMs: [2]int{0, 60000},
	},
	{
		Name:        "evening_active",
		ActiveHours: []int{17, 18, 19, 20, 21, 22, 23},
		DelayMs:     DelayRange{1200, 400, 600, 3000},
		ViewDelayMs: DelayRange{1400, 500, 700, 3500},
		ReactionProbability: 0.75, PreferredReactions: []string{"🔥", "❤️", "🎉", "👏"},
		ReadDepth: ReadDepth{2, 6}, SkipProbability: 0.03,
		AdClickProbability: 0.78, AdJoinBotProbability: 0.90, AdJoinChannelProbability: 0.50,
		Burstiness: 0.35, SessionStartJitterMs: [2]int{0, 45000},
	},
	{
		Name:        "night_owl",
		ActiveHours: []int{0, 1, 2, 21, 22, 23},
		DelayMs:     DelayRange{2400, 700, 1200, 5500},
		ViewDelayMs: DelayRange{2800, 800, 1500, 6500},
		ReactionProbability: 0.50, PreferredReactions: []string{"❤️", "👍"},
		ReadDepth: ReadDepth{2, 5}, SkipProbability: 0.05,
		AdClickProbability: 0.65, AdJoinBotProbability: 0.80, AdJoinChannelProbability: 0.35,
		Burstiness: 0.25, SessionStartJitterMs: [2]int{0, 90000},
	},
	{
		Name:        "weekend_heavy",
		ActiveHours: []int{9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22},
		DelayMs:     DelayRange{1000, 300, 500, 2500},
		ViewDelayMs: DelayRange{1200, 400, 600, 3000},
		ReactionProbability: 0.80, PreferredReactions: []string{"🎉", "🔥", "❤️", "👏", "💯"},
		ReadDepth: ReadDepth{3, 8}, SkipProbability: 0.02,
		AdClickProbability: 0.85, AdJoinBotProbability: 0.92, AdJoinChannelProbability: 0.65,
		Burstiness: 0.4, SessionStartJitterMs: [2]int{0, 30000},
	},
	{
		Name:        "ghost",
		ActiveHours: []int{8, 13, 20},
		DelayMs:     DelayRange{4000, 1200, 2000, 9000},
		ViewDelayMs: DelayRange{5000, 1500, 2500, 12000},
		ReactionProbability: 0.10, PreferredReactions: []string{"👍"},
		ReadDepth: ReadDepth{1, 2}, SkipProbability: 0.20,
		AdClickProbability: 0.30, AdJoinBotProbability: 0.50, AdJoinChannelProbability: 0.10,
		Burstiness: 0.1, SessionStartJitterMs: [2]int{0, 180000},
	},
}

// Profiles — read-only access to all 10
func Profiles() []Profile {
	out := make([]Profile, len(profiles))
	copy(out, profiles)
	return out
}

// ═══════════════════════════════════════════════════════════
// Seed — main() မှာ တစ်ခါ ခေါ်ရမယ်
// ═══════════════════════════════════════════════════════════

func Seed() error {
	for _, p := range profiles {
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}
		isWarmup := p.Name == "fast_scroller"
		if err := db.InsertBehaviorProfile(p.Name, string(data), isWarmup); err != nil {
			return err
		}
	}
	return nil
}

// ═══════════════════════════════════════════════════════════
// Warmup — new account အတွက် delay × 2.5, probability လျှော့
// ═══════════════════════════════════════════════════════════

// ApplyWarmup — Node.js applyWarmup() ရဲ့ 1:1 equivalent
func ApplyWarmup(p Profile) Profile {
	out := p // value copy
	out.DelayMs.Mean *= 2.5
	out.ViewDelayMs.Mean *= 2.5
	out.ReactionProbability *= 0.4
	out.AdClickProbability *= 0.2
	return out
}

// ═══════════════════════════════════════════════════════════
// PickProfileForAccount — age-based selection
// ═══════════════════════════════════════════════════════════

// PickProfileForAccount — Node.js pickProfileForAccount() ရဲ့ 1:1 equivalent
//
//	age < 7d  → warmup profile (fast_scroller × 2.5 delays)
//	age > 30d && health > 80 → random from reactor/clicker/evening_active
//	otherwise → random from non-ghost, non-warmup
func PickProfileForAccount(account *db.Account, allProfiles []*db.BehaviorProfile) Profile {
	ageDays := 0.0
	if account.WarmupStartedAt > 0 {
		ageDays = float64(time.Now().UnixMilli()-account.WarmupStartedAt) / 86400000.0
	}

	// ─── Warmup (< 7 days) ───
	if ageDays < 7 {
		var w *db.BehaviorProfile
		for _, p := range allProfiles {
			if p.IsWarmup {
				w = p
				break
			}
		}
		if w == nil && len(allProfiles) > 0 {
			w = allProfiles[0]
		}
		if w != nil {
			var prof Profile
			if json.Unmarshal([]byte(w.ProfileJSON), &prof) == nil {
				return ApplyWarmup(prof)
			}
		}
	}

	// ─── Mature (age > 30d && health > 80) ───
	if ageDays > 30 && account.HealthScore > 80 {
		good := []string{"reactor", "clicker", "evening_active"}
		name := good[rand.Intn(len(good))]
		for _, p := range allProfiles {
			if p.Name == name {
				var prof Profile
				if json.Unmarshal([]byte(p.ProfileJSON), &prof) == nil {
					return prof
				}
			}
		}
	}

	// ─── General pool (non-ghost, non-warmup) ───
	var pool []*db.BehaviorProfile
	for _, p := range allProfiles {
		if p.Name == "ghost" || p.IsWarmup {
			continue
		}
		pool = append(pool, p)
	}
	if len(pool) == 0 {
		pool = allProfiles
	}
	if len(pool) > 0 {
		p := pool[rand.Intn(len(pool))]
		var prof Profile
		if json.Unmarshal([]byte(p.ProfileJSON), &prof) == nil {
			return prof
		}
	}

	// ─── Fallback ───
	return profiles[0]
}

// ═══════════════════════════════════════════════════════════
// Sampling helpers — watcher က သုံးမယ်
// ═══════════════════════════════════════════════════════════

// SampleDelay — truncated normal distribution → [min, max]
// Box-Muller transform သုံး
func SampleDelay(r *rand.Rand, dr DelayRange) time.Duration {
	if dr.Std <= 0 {
		return time.Duration(dr.Mean) * time.Millisecond
	}
	// Box-Muller
	u1 := r.Float64()
	u2 := r.Float64()
	if u1 < 1e-9 {
		u1 = 1e-9
	}
	z := math.Sqrt(-2.0*math.Log(u1)) * math.Cos(2.0*math.Pi*u2)
	v := dr.Mean + z*dr.Std
	if v < dr.Min {
		v = dr.Min
	}
	if v > dr.Max {
		v = dr.Max
	}
	return time.Duration(v) * time.Millisecond
}

// ShouldReact — random < reactionProbability
func ShouldReact(r *rand.Rand, p Profile) bool {
	return r.Float64() < p.ReactionProbability
}

// ShouldSkip — random < skipProbability
func ShouldSkip(r *rand.Rand, p Profile) bool {
	return r.Float64() < p.SkipProbability
}

// ShouldClickAd — random < adClickProbability
func ShouldClickAd(r *rand.Rand, p Profile) bool {
	return r.Float64() < p.AdClickProbability
}

// ShouldJoinBot — random < adJoinBotProbability
func ShouldJoinBot(r *rand.Rand, p Profile) bool {
	return r.Float64() < p.AdJoinBotProbability
}

// ShouldJoinChannel — random < adJoinChannelProbability
func ShouldJoinChannel(r *rand.Rand, p Profile) bool {
	return r.Float64() < p.AdJoinChannelProbability
}

// PickReaction — preferredReactions ကနေ random
func PickReaction(r *rand.Rand, p Profile) string {
	if len(p.PreferredReactions) == 0 {
		return "👍"
	}
	return p.PreferredReactions[r.Intn(len(p.PreferredReactions))]
}

// ReadDepthCount — readDepth ကနေ random count
func ReadDepthCount(r *rand.Rand, p Profile) int {
	if p.ReadDepth.Max <= p.ReadDepth.Min {
		return p.ReadDepth.Min
	}
	return p.ReadDepth.Min + r.Intn(p.ReadDepth.Max-p.ReadDepth.Min+1)
}

// IsActiveHour — လက်ရှိ hour က profile ရဲ့ activeHours ထဲမှာ ရှိ/မရှိ
func IsActiveHour(p Profile, hour int) bool {
	for _, h := range p.ActiveHours {
		if h == hour {
			return true
		}
	}
	return false
}

// SessionStartJitter — session စတင်ချိန် random delay (0..max ms)
func SessionStartJitter(r *rand.Rand, p Profile) time.Duration {
	if p.SessionStartJitterMs[1] <= 0 {
		return 0
	}
	ms := r.Intn(p.SessionStartJitterMs[1] + 1)
	if ms < p.SessionStartJitterMs[0] {
		ms = p.SessionStartJitterMs[0]
	}
	return time.Duration(ms) * time.Millisecond
}
