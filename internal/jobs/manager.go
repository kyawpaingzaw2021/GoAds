package jobs

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/watcher"
)

const editInterval = 10 * time.Second

type Job struct {
	RunID     int64
	Type      string
	ActorID   string
	StartedAt time.Time
	cancel    context.CancelFunc

	superMsgIDs map[int64]int
	lastEdit   time.Time
}

type Manager struct {
	mu       sync.RWMutex
	active   map[int64]*Job
	bot      *tgbot.Bot
	superIDs []int64
}

func New(bot *tgbot.Bot, superIDs []int64) *Manager {
	return &Manager{
		active:   make(map[int64]*Job),
		bot:      bot,
		superIDs: superIDs,
	}
}

func (m *Manager) StartWatch(ctx context.Context, actorID string) (int64, error) {
	m.mu.RLock()
	for _, j := range m.active {
		if j.Type == "watch" {
			runID := j.RunID
			m.mu.RUnlock()
			return 0, fmt.Errorf("Watch run #%d လက်ရှိ run နေတယ်။ 🛑 Stop Watcher နှိပ်ပါ", runID)
		}
	}
	m.mu.RUnlock()

	accounts, _ := db.CountAccounts()
	if accounts == 0 {
		return 0, fmt.Errorf("Account မရှိပါ")
	}

	runID, err := db.CreateRun("watch", "manual", actorID, accounts)
	if err != nil {
		return 0, err
	}

	jobCtx, cancel := context.WithCancel(ctx)
	job := &Job{
		RunID:     runID,
		Type:      "watch",
		ActorID:   actorID,
		StartedAt: time.Now(),
		cancel:    cancel,
	}

	m.mu.Lock()
	m.active[runID] = job
	m.mu.Unlock()

	go m.runWatcher(jobCtx, job)
	return runID, nil
}

func (m *Manager) StopWatch() (int64, error) {
	m.mu.RLock()
	var target *Job
	for _, j := range m.active {
		if j.Type == "watch" {
			target = j
			break
		}
	}
	m.mu.RUnlock()
	if target == nil {
		return 0, fmt.Errorf("လက်ရှိ Run နေတဲ့ Watcher မရှိပါ")
	}
	target.cancel()
	return target.RunID, nil
}

func (m *Manager) runWatcher(ctx context.Context, job *Job) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("watcher panic: %v", r)
			_ = db.FailRun(job.RunID, fmt.Sprintf("panic: %v", r))
		}
		m.mu.Lock()
		delete(m.active, job.RunID)
		m.mu.Unlock()
		job.cancel()
	}()

	emit := func(e watcher.Event) {
		m.handleEvent(ctx, job, e)
	}

	if err := watcher.Watch(ctx, watcher.WatchOptions{ActorID: job.ActorID}, emit); err != nil {
		_ = db.FailRun(job.RunID, err.Error())
		m.sendToSuper(ctx, fmt.Sprintf("❌ <b>Watch failed</b>\n%s", err.Error()))
	}
}

func (m *Manager) handleEvent(ctx context.Context, job *Job, e watcher.Event) {
	switch e.Type {
	case "start":
		_ = db.UpdateRunProgress(job.RunID, 0, toInt(e.Data["total"]))
		text := fmt.Sprintf(
			"🚀 <b>WATCH — START</b>\n━━━━━━━━━━━━━━━━━━━━\n👤 Items: <b>%v</b>\n⚡ Concurrency: <b>%v</b>\n\n⏳ စောင့်ပါ...",
			e.Data["total"], e.Data["concurrency"],
		)
		m.sendStartMessage(ctx, job, text)

	case "progress":
		if time.Since(job.lastEdit) < editInterval {
			return
		}
		job.lastEdit = time.Now()

		done := toInt(e.Data["done"])
		total := toInt(e.Data["total"])
		_ = db.UpdateRunProgress(job.RunID, done, total)
		success := toInt(e.Data["success"])
		failed := toInt(e.Data["failed"])
		joined := toInt(e.Data["joined"])
		views := toInt(e.Data["views"])
		reactions := toInt(e.Data["reactions"])
		adsViewed := toInt(e.Data["adsViewed"])
		clicks := toInt(e.Data["clicks"])
		adsJoined := toInt(e.Data["adsJoined"])
		shares := toInt(e.Data["shares"])
		pct := 0
		if total > 0 {
			pct = done * 100 / total
		}

		text := fmt.Sprintf(
			"📊 <b>WATCH — LIVE</b>\n━━━━━━━━━━━━━━━━━━━━\n"+
				"🔄 Progress: <b>%d</b> / %d (%d%%)\n"+
				"%s\n\n"+
				"➕ Joined: <b>%d</b>\n"+
				"📄 Views: <b>%d</b>\n"+
				"❤️ React: <b>%d</b>\n"+
				"📤 Share: <b>%d</b>\n"+
				"📢 Ads: <b>%d</b>\n"+
				"🖱️ Clicks: <b>%d</b>\n"+
				"🔗 Ad Join: <b>%d</b>\n\n"+
				"✅ Success: <b>%d</b>\n❌ Failed: <b>%d</b>",
			done, total, pct, progressBar(done, total, 12),
			joined, views, reactions, shares, adsViewed, clicks, adsJoined,
			success, failed,
		)
		m.editSuperMessage(ctx, job, text)

	case "done":
		success := toInt(e.Data["success"])
		failed := toInt(e.Data["failed"])
		total := toInt(e.Data["total"])
		elapsed := toFloat(e.Data["elapsedSec"])
		joined := toInt(e.Data["joined"])
		views := toInt(e.Data["views"])
		reactions := toInt(e.Data["reactions"])
		adsViewed := toInt(e.Data["adsViewed"])
		clicks := toInt(e.Data["clicks"])
		adsJoined := toInt(e.Data["adsJoined"])
		shares := toInt(e.Data["shares"])

		_ = db.FinishRun(job.RunID, success, failed, "{}")

		text := fmt.Sprintf(
			"✅ <b>WATCH — COMPLETE</b>\n━━━━━━━━━━━━━━━━━━━━\n"+
				"⏱ Time: <b>%s</b>\n"+
				"👤 Success: <b>%d</b> / %d\n"+
				"❌ Failed: <b>%d</b>\n"+
				"%s\n\n"+
				"➕ Joined: <b>%d</b>\n"+
				"📄 Views: <b>%d</b>\n"+
				"❤️ React: <b>%d</b>\n"+
				"📤 Share: <b>%d</b>\n"+
				"📢 Ads: <b>%d</b>\n"+
				"🖱️ Clicks: <b>%d</b>\n"+
				"🔗 Ad Join: <b>%d</b>",
			fmtDuration(elapsed), success, total, failed, progressBar(success, total, 12),
			joined, views, reactions, shares, adsViewed, clicks, adsJoined,
		)
		m.editSuperMessage(ctx, job, text)
	}
}

func (m *Manager) sendStartMessage(ctx context.Context, job *Job, text string) {
	if job.superMsgIDs == nil {
		job.superMsgIDs = make(map[int64]int)
	}
	for _, id := range m.superIDs {
		msg, err := m.bot.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID:    id,
			Text:      text,
			ParseMode: models.ParseModeHTML,
		})
		if err != nil {
			log.Printf("sendStart(%d): %v", id, err)
			continue
		}
		job.superMsgIDs[id] = msg.ID
	}
}

func (m *Manager) editSuperMessage(ctx context.Context, job *Job, text string) {
	if len(job.superMsgIDs) == 0 {
		return
	}
	for _, id := range m.superIDs {
		mid, ok := job.superMsgIDs[id]
		if !ok || mid == 0 {
			continue
		}
		_, err := m.bot.EditMessageText(ctx, &tgbot.EditMessageTextParams{
			ChatID:    id,
			MessageID: mid,
			Text:      text,
			ParseMode: models.ParseModeHTML,
		})
		if err != nil && !strings.Contains(strings.ToLower(err.Error()), "not modified") {
			log.Printf("editSuper(%d): %v", id, err)
		}
	}
}

func (m *Manager) sendToSuper(ctx context.Context, text string) {
	for _, id := range m.superIDs {
		_, _ = m.bot.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID:    id,
			Text:      text,
			ParseMode: models.ParseModeHTML,
		})
	}
}

func progressBar(done, total, width int) string {
	if total <= 0 {
		return strings.Repeat("⬜", width)
	}
	filled := done * width / total
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	return strings.Repeat("🟩", filled) + strings.Repeat("⬜", width-filled)
}

func fmtDuration(sec float64) string {
	if sec < 0 {
		return "—"
	}
	s := int(sec)
	h := s / 3600
	m := (s % 3600) / 60
	rem := s % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm %ds", m, rem)
}

func toInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	}
	return 0
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case int64:
		return float64(x)
	}
	return 0
}

// IsWatchActive — check if a watch job is currently running
func (m *Manager) IsWatchActive() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, j := range m.active {
		if j.Type == "watch" {
			return true
		}
	}
	return false
}
