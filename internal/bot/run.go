package bot

import (
	"context"
	"fmt"
	"strconv"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)

// handleRunWatcher — starts a watch run (superadmin only)
func handleRunWatcher(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		if update.CallbackQuery != nil {
			answerCbWithText(ctx, b, update, "⛔ Super Admin သာ")
		}
		return
	}

	if rt.JobMgr == nil {
		editOrSend(ctx, b, update, "❌ Job manager not initialized", nil)
		return
	}

	runID, err := rt.JobMgr.StartWatch(ctx, userID)
	if err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("⚠️ %s", err.Error()), nil)
		return
	}

	if update.CallbackQuery != nil {
		answerCbWithText(ctx, b, update, fmt.Sprintf("▶️ Run #%d", runID))
	}
	// Job manager sends its own start message
}

// handleStopWatcher — stops the active watch run
func handleStopWatcher(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		if update.CallbackQuery != nil {
			answerCbWithText(ctx, b, update, "⛔ Super Admin သာ")
		}
		return
	}

	if rt.JobMgr == nil {
		editOrSend(ctx, b, update, "❌ Job manager not initialized", nil)
		return
	}

	runID, err := rt.JobMgr.StopWatch()
	if err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("⚠️ %s", err.Error()), nil)
		return
	}

	logErr(db.StopRun(runID), "StopRun")
	_ = db.Audit("watch_run_stop", userID, map[string]any{"runId": runID})

	if update.CallbackQuery != nil {
		answerCbWithText(ctx, b, update, "🛑")
	}
	editOrSend(ctx, b, update, fmt.Sprintf("🛑 Watch run #%d ကို ရပ်လိုက်ပါပြီ", runID), nil)
}

