package bot

import (
	"context"
	"fmt"
	"log"
	"strconv"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/scheduler"
)

// defaultSchedulerCallback — fires when schedule ticks
func defaultSchedulerCallback() {
	if rt.JobMgr == nil {
		log.Printf("scheduler: rt.JobMgr not ready")
		return
	}
	if rt.Ctx == nil {
		log.Printf("scheduler: rt.Ctx not ready")
		return
	}
	_, err := rt.JobMgr.StartWatch(rt.Ctx, "scheduler")
	if err != nil {
		log.Printf("scheduler: auto-run failed: %v", err)
		return
	}
	log.Printf("scheduler: auto-run started")
}

// handleScheduleMenu — show schedule status
func handleScheduleMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	status := scheduler.GetStatus()

	var sb string
	sb += "⏰ <b>SCHEDULE</b>\n\n"
	if status.Active {
		sb += "Status: <b>✅ Active</b>\n"
		sb += fmt.Sprintf("Interval: <b>%dh</b>\n\n", status.Interval)
	} else {
		sb += "Status: <b>❌ Inactive</b>\n"
		if status.Config > 0 {
			sb += fmt.Sprintf("Last interval: <b>%dh</b>\n\n", status.Config)
		} else {
			sb += "\n"
		}
	}
	sb += "Interval ရွေးပြီး အဖွင့်/အပိတ် လုပ်ပါ"

	kb := scheduleKeyboard(status.Active)
	editOrSend(ctx, b, update, sb, kb)
}

// handleScheduleSetHours — set interval and start
func handleScheduleSetHours(ctx context.Context, b *tgbot.Bot, update *models.Update, hours int) {
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		answerCbWithText(ctx, b, update, "⛔ Super Admin သာ")
		return
	}

	if rt.Ctx == nil {
		answerCbWithText(ctx, b, update, "❌ Bot not ready")
		return
	}

	err := scheduler.Start(rt.Ctx, hours, defaultSchedulerCallback)
	if err != nil {
		answerCbWithText(ctx, b, update, "❌ "+err.Error())
		return
	}
	answerCbWithText(ctx, b, update, fmt.Sprintf("✅ %dh schedule စပြီး", hours))

	_ = db.Audit("schedule_start", userID, map[string]any{"hours": hours})

	// Refresh menu
	status := scheduler.GetStatus()
	text := buildScheduleText(status)
	kb := scheduleKeyboard(status.Active)
	editOrSend(ctx, b, update, text, kb)
}

// handleScheduleStart — resume with last interval (or default 1h)
func handleScheduleStart(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		answerCbWithText(ctx, b, update, "⛔ Super Admin သာ")
		return
	}

	status := scheduler.GetStatus()
	hours := status.Config
	if hours < 1 || hours > 4 {
		hours = 1
	}
	handleScheduleSetHours(ctx, b, update, hours)
}

// handleScheduleStop
func handleScheduleStop(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		answerCbWithText(ctx, b, update, "⛔ Super Admin သာ")
		return
	}

	if err := scheduler.Stop(); err != nil {
		answerCbWithText(ctx, b, update, "❌ "+err.Error())
		return
	}
	answerCbWithText(ctx, b, update, "⏹️ Schedule ရပ်")

	_ = db.Audit("schedule_stop", userID, nil)

	status := scheduler.GetStatus()
	text := buildScheduleText(status)
	kb := scheduleKeyboard(status.Active)
	editOrSend(ctx, b, update, text, kb)
}

// ═══════════════════════════════════════════════════════════
// Helpers
// ═══════════════════════════════════════════════════════════

func buildScheduleText(status scheduler.Status) string {
	var sb string
	sb += "⏰ <b>SCHEDULE</b>\n\n"
	if status.Active {
		sb += "Status: <b>✅ Active</b>\n"
		sb += fmt.Sprintf("Interval: <b>%dh</b>\n\n", status.Interval)
	} else {
		sb += "Status: <b>❌ Inactive</b>\n"
		if status.Config > 0 {
			sb += fmt.Sprintf("Last interval: <b>%dh</b>\n\n", status.Config)
		} else {
			sb += "\n"
		}
	}
	sb += "Interval ရွေးပြီး အဖွင့်/အပိတ် လုပ်ပါ"
	return sb
}

func scheduleKeyboard(isActive bool) *models.InlineKeyboardMarkup {
	var toggleBtn models.InlineKeyboardButton
	if isActive {
		toggleBtn = models.InlineKeyboardButton{Text: "🔴 Turn OFF", CallbackData: "schedule_stop"}
	} else {
		toggleBtn = models.InlineKeyboardButton{Text: "🟢 Turn ON", CallbackData: "schedule_start"}
	}

	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "🕐 1h", CallbackData: "schedule_1h"},
				{Text: "🕑 2h", CallbackData: "schedule_2h"},
				{Text: "🕒 3h", CallbackData: "schedule_3h"},
				{Text: "🕓 4h", CallbackData: "schedule_4h"},
			},
			{toggleBtn},
			{{Text: "🔙 Back", CallbackData: "menu_back"}},
		},
	}
}

// ═══════════════════════════════════════════════════════════
// Callback wrappers
// ═══════════════════════════════════════════════════════════

func handleScheduleMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleScheduleMenu(ctx, b, update)
}

func handleSchedule1h(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleScheduleSetHours(ctx, b, update, 1)
}

func handleSchedule2h(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleScheduleSetHours(ctx, b, update, 2)
}

func handleSchedule3h(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleScheduleSetHours(ctx, b, update, 3)
}

func handleSchedule4h(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleScheduleSetHours(ctx, b, update, 4)
}

func handleScheduleStartCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleScheduleStart(ctx, b, update)
}

func handleScheduleStopCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleScheduleStop(ctx, b, update)
}
