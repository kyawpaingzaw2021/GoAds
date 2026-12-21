package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)

// handleConfigMenu — config main menu
func handleConfigMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	f := cfg.Features
	l := cfg.Limits
	bt := cfg.Batch

	viewPct := f.ViewPosts.Percentage
	reactPct := f.SendReaction.Percentage
	clickPct := int(f.WatchAds.ClickRate * 100)

	var sb strings.Builder
	sb.WriteString("⚙️ <b>CONFIG</b>\n\n")
	sb.WriteString(fmt.Sprintf("➕ Join      : %s\n", emojiOnOff(f.JoinChannel)))
	sb.WriteString(fmt.Sprintf("📄 View      : %d%%\n", viewPct))
	sb.WriteString(fmt.Sprintf("❤️ React     : %d%%\n", reactPct))
	sb.WriteString(fmt.Sprintf("📢 Ads Click : %d%%\n", clickPct))
	sb.WriteString(fmt.Sprintf("📤 Share     : %d%% (%s)\n", f.SharePosts.Percentage, emojiOnOff(f.SharePosts.Enabled)))
	sb.WriteString(fmt.Sprintf("📊 Post Count: %d\n", l.PostCount))
	sb.WriteString(fmt.Sprintf("⚡ Concurrency: %d", bt.Concurrency))

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: fmt.Sprintf("➕ Join: %s", emojiOnOff(f.JoinChannel)), CallbackData: "toggle_join"}},
			{{Text: fmt.Sprintf("📄 View: %d%%", viewPct), CallbackData: "view_pct_menu"}},
			{{Text: fmt.Sprintf("❤️ React: %d%%", reactPct), CallbackData: "react_pct_menu"}},
			{{Text: fmt.Sprintf("📢 Ads Click: %d%%", clickPct), CallbackData: "ads_click_menu"}},
			{{Text: fmt.Sprintf("📤 Share: %d%% %s", f.SharePosts.Percentage, emojiOnOff(f.SharePosts.Enabled)), CallbackData: "share_pct_menu"}},
			{{Text: fmt.Sprintf("📊 Post Count: %d", l.PostCount), CallbackData: "post_count_menu"}},
			{{Text: fmt.Sprintf("⚡ Concurrency: %d", bt.Concurrency), CallbackData: "concurrency_menu"}},
			{{Text: "🔙 Back", CallbackData: "menu_back"}},
		},
	}
	editOrSend(ctx, b, update, sb.String(), kb)
}

// handleToggleJoin — toggle joinChannel
func handleToggleJoin(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	cfg.Features.JoinChannel = !cfg.Features.JoinChannel
	if err := config.Save(cfg); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Save: %s", err.Error()), BackInline("config_menu"))
		return
	}
	_ = db.Audit("config_toggle", userID, map[string]any{"key": "joinChannel", "val": cfg.Features.JoinChannel})

	handleConfigMenu(ctx, b, update)
}

// handleToggleAds — toggle watchAds.enabled
func handleToggleAds(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	cfg.Features.WatchAds.Enabled = !cfg.Features.WatchAds.Enabled
	if err := config.Save(cfg); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Save: %s", err.Error()), BackInline("config_menu"))
		return
	}
	_ = db.Audit("config_toggle", userID, map[string]any{"key": "watchAds", "val": cfg.Features.WatchAds.Enabled})

	handleAdsClickMenu(ctx, b, update)
}

// handleViewPctMenu — view % menu
func handleViewPctMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	cur := cfg.Features.ViewPosts.Percentage

	text := fmt.Sprintf("📄 <b>VIEW %%</b>\n\nလက်ရှိ: <b>%d%%</b>\n\nPost တစ်ခုစီကို account ရဲ့ %d%% က view လုပ်မည်", cur, cur)
	kb := percentageKeyboard("view_pct", cur, "config_menu")
	editOrSend(ctx, b, update, text, kb)
}

// handleViewPctSet — set view %
func handleViewPctSet(ctx context.Context, b *tgbot.Bot, update *models.Update, n int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}
	if n < 0 || n > 100 {
		return
	}

	cfg := config.Get()
	cfg.Features.ViewPosts.Enabled = true
	cfg.Features.ViewPosts.Percentage = n
	if err := config.Save(cfg); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Save: %s", err.Error()), BackInline("config_menu"))
		return
	}
	_ = db.Audit("config_set", userID, map[string]any{"key": "viewPct", "val": n})

	handleViewPctMenu(ctx, b, update)
}

// handleReactPctMenu — react % menu
func handleReactPctMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	cur := cfg.Features.SendReaction.Percentage

	text := fmt.Sprintf("❤️ <b>REACT %%</b>\n\nလက်ရှိ: <b>%d%%</b>\n\nViewed posts ရဲ့ %d%% ကို react လုပ်မည်", cur, cur)
	kb := percentageKeyboard("react_pct", cur, "config_menu")
	editOrSend(ctx, b, update, text, kb)
}

// handleReactPctSet
func handleReactPctSet(ctx context.Context, b *tgbot.Bot, update *models.Update, n int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}
	if n < 0 || n > 100 {
		return
	}

	cfg := config.Get()
	cfg.Features.SendReaction.Enabled = true
	cfg.Features.SendReaction.Percentage = n
	if err := config.Save(cfg); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Save: %s", err.Error()), BackInline("config_menu"))
		return
	}
	_ = db.Audit("config_set", userID, map[string]any{"key": "reactPct", "val": n})

	handleReactPctMenu(ctx, b, update)
}

// handleAdsClickMenu — ads click rate menu
func handleAdsClickMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	enabled := cfg.Features.WatchAds.Enabled
	clickPct := int(cfg.Features.WatchAds.ClickRate * 100)

	text := fmt.Sprintf(
		"📢 <b>ADS CLICK</b>\n\n"+
			"Status: <b>%s</b>\n"+
			"Click rate: <b>%d%%</b>\n\n"+
			"Sponsored ads တွေရဲ့ %d%% ကို click လုပ်မည်",
		emojiOnOff(enabled), clickPct, clickPct,
	)

	var rows [][]models.InlineKeyboardButton
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: fmt.Sprintf("Toggle: %s", emojiOnOff(enabled)), CallbackData: "toggle_ads"},
	})

	// Click rate presets: 0, 25, 50, 75, 100
	presets := []int{0, 25, 50, 75, 100}
	var row []models.InlineKeyboardButton
	for _, p := range presets {
		label := fmt.Sprintf("%d%%", p)
		if p == clickPct {
			label = "✅ " + label
		}
		row = append(row, models.InlineKeyboardButton{
			Text:         label,
			CallbackData: fmt.Sprintf("ads_click_%d", p),
		})
	}
	rows = append(rows, row)
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "config_menu"},
	})

	editOrSend(ctx, b, update, text, &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// handleAdsClickSet
func handleAdsClickSet(ctx context.Context, b *tgbot.Bot, update *models.Update, pct int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}
	if pct < 0 || pct > 100 {
		return
	}

	cfg := config.Get()
	cfg.Features.WatchAds.Enabled = true
	cfg.Features.WatchAds.ClickRate = float64(pct) / 100.0
	if err := config.Save(cfg); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Save: %s", err.Error()), BackInline("config_menu"))
		return
	}
	_ = db.Audit("config_set", userID, map[string]any{"key": "adsClick", "val": pct})

	handleAdsClickMenu(ctx, b, update)
}

// handlePostCountMenu
func handlePostCountMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	cur := cfg.Limits.PostCount

	text := fmt.Sprintf("📊 <b>POST COUNT</b>\n\nလက်ရှိ: <b>%d</b>\n\nPer channel / per account", cur)
	kb := postCountKeyboard(cur)
	editOrSend(ctx, b, update, text, kb)
}

// handlePostCountSet
func handlePostCountSet(ctx context.Context, b *tgbot.Bot, update *models.Update, n int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}
	if n < 1 || n > 30 {
		return
	}

	cfg := config.Get()
	cfg.Limits.PostCount = n
	if err := config.Save(cfg); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Save: %s", err.Error()), BackInline("config_menu"))
		return
	}
	_ = db.Audit("config_set", userID, map[string]any{"key": "postCount", "val": n})

	handlePostCountMenu(ctx, b, update)
}

// handlePostCountCustom — prompt for custom input
func handlePostCountCustom(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}

	SetState(userID, &State{Action: "await_post_count"})
	editOrSend(ctx, b, update,
		"✏️ Post count ထည့်ပါ (1-30)\n\n❌ /cancel",
		BackCancelInline("post_count_menu"))
}

// handlePostCountInput — process custom input
func handlePostCountInput(ctx context.Context, b *tgbot.Bot, update *models.Update, state *State) bool {
	if update.Message == nil || update.Message.Text == "" {
		return false
	}
	userID := strconv.FormatInt(update.Message.From.ID, 10)
	chatID := update.Message.Chat.ID

	n, err := strconv.Atoi(strings.TrimSpace(update.Message.Text))
	if err != nil || n < 1 || n > 30 {
		sendText(ctx, b, chatID, "❌ 1-30 အတွင်း ဖြစ်ရမည်", nil)
		return true
	}

	cfg := config.Get()
	cfg.Limits.PostCount = n
	if err := config.Save(cfg); err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ %s", err.Error()), nil)
		return true
	}
	_ = db.Audit("config_set", userID, map[string]any{"key": "postCount", "val": n})
	ClearState(userID)

	sendText(ctx, b, chatID, fmt.Sprintf("✅ Post Count = <b>%d</b>", n), BackInline("config_menu"))
	return true
}

// handleConcurrencyMenu
func handleConcurrencyMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	cur := cfg.Batch.Concurrency

	text := fmt.Sprintf(
		"⚡ <b>CONCURRENCY</b>\n\n"+
			"လက်ရှိ: <b>%d</b>\n\n"+
			"4GB VPS → 15 ကို အကြံပြုသည်\n"+
			"8GB VPS → 30-50",
		cur,
	)
	kb := concurrencyKeyboard(cur)
	editOrSend(ctx, b, update, text, kb)
}

// handleConcurrencySet
func handleConcurrencySet(ctx context.Context, b *tgbot.Bot, update *models.Update, n int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}

	valid := false
	for _, v := range []int{5, 10, 15, 20, 25, 30, 50} {
		if v == n {
			valid = true
			break
		}
	}
	if !valid {
		return
	}

	cfg := config.Get()
	cfg.Batch.Concurrency = n
	if err := config.Save(cfg); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Save: %s", err.Error()), BackInline("config_menu"))
		return
	}
	_ = db.Audit("config_set", userID, map[string]any{"key": "concurrency", "val": n})

	handleConcurrencyMenu(ctx, b, update)
}

// ═══════════════════════════════════════════════════════════
// Keyboards
// ═══════════════════════════════════════════════════════════

func percentageKeyboard(prefix string, current int, backTarget string) *models.InlineKeyboardMarkup {
	opts := []int{30, 50, 70, 80, 90, 100}
	var rows [][]models.InlineKeyboardButton
	var row []models.InlineKeyboardButton
	for _, n := range opts {
		label := fmt.Sprintf("%d%%", n)
		if current == n {
			label = "✅ " + label
		}
		row = append(row, models.InlineKeyboardButton{
			Text:         label,
			CallbackData: fmt.Sprintf("%s_%d", prefix, n),
		})
		if len(row) == 3 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: backTarget},
	})
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func postCountKeyboard(current int) *models.InlineKeyboardMarkup {
	opts := []int{5, 10, 15, 20, 25, 30}
	var rows [][]models.InlineKeyboardButton
	var row []models.InlineKeyboardButton
	for _, n := range opts {
		label := strconv.Itoa(n)
		if current == n {
			label = "✅ " + label
		}
		row = append(row, models.InlineKeyboardButton{
			Text:         label,
			CallbackData: fmt.Sprintf("pc_%d", n),
		})
		if len(row) == 3 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "✏️ Custom", CallbackData: "pc_custom"},
	})
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "config_menu"},
	})
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func concurrencyKeyboard(current int) *models.InlineKeyboardMarkup {
	opts := []int{5, 10, 15, 20, 25, 30, 50}
	var rows [][]models.InlineKeyboardButton
	var row []models.InlineKeyboardButton
	for _, n := range opts {
		label := strconv.Itoa(n)
		if current == n {
			label = "✅ " + label
		}
		row = append(row, models.InlineKeyboardButton{
			Text:         label,
			CallbackData: fmt.Sprintf("cc_%d", n),
		})
		if len(row) == 3 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "config_menu"},
	})
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func emojiOnOff(b bool) string {
	if b {
		return "✅"
	}
	return "❌"
}

// ═══════════════════════════════════════════════════════════
// Share pct menu + toggle
// ═══════════════════════════════════════════════════════════

func handleSharePctMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	enabled := cfg.Features.SharePosts.Enabled
	cur := cfg.Features.SharePosts.Percentage

	text := fmt.Sprintf(
		"📤 <b>SHARE</b>\n\n"+
			"Status: <b>%s</b>\n"+
			"Share rate: <b>%d%%</b>\n\n"+
			"Viewed posts ရဲ့ %d%% ကို Saved Messages ကို forward လုပ်မည်\n"+
			"(external chat ကို မပို့ — ကိုယ့် account ထဲပဲ)",
		emojiOnOff(enabled), cur, cur,
	)

	var rows [][]models.InlineKeyboardButton
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: fmt.Sprintf("Toggle: %s", emojiOnOff(enabled)), CallbackData: "toggle_share"},
	})

	// Share % presets: 0, 5, 10, 20, 30, 50
	presets := []int{0, 5, 10, 20, 30, 50}
	var row []models.InlineKeyboardButton
	for _, p := range presets {
		label := fmt.Sprintf("%d%%", p)
		if p == cur {
			label = "✅ " + label
		}
		row = append(row, models.InlineKeyboardButton{
			Text:         label,
			CallbackData: fmt.Sprintf("%s%d", cbSharePctPrefix, p),
		})
		if len(row) == 3 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "config_menu"},
	})

	editOrSend(ctx, b, update, text, &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

func handleSharePctSet(ctx context.Context, b *tgbot.Bot, update *models.Update, pct int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}
	if pct < 0 || pct > 100 {
		return
	}

	cfg := config.Get()
	cfg.Features.SharePosts.Enabled = pct > 0
	cfg.Features.SharePosts.Percentage = pct
	if err := config.Save(cfg); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Save: %s", err.Error()), BackInline("config_menu"))
		return
	}
	_ = db.Audit("config_set", userID, map[string]any{"key": "sharePct", "val": pct})

	handleSharePctMenu(ctx, b, update)
}

func handleToggleShare(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || user.Role != "superadmin" {
		return
	}

	cfg := config.Get()
	cfg.Features.SharePosts.Enabled = !cfg.Features.SharePosts.Enabled
	if err := config.Save(cfg); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Save: %s", err.Error()), BackInline("config_menu"))
		return
	}
	_ = db.Audit("config_toggle", userID, map[string]any{"key": "sharePosts", "val": cfg.Features.SharePosts.Enabled})

	handleSharePctMenu(ctx, b, update)
}
