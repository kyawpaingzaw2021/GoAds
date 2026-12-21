package bot

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/jobs"
	"github.com/kyawpaingzaw2021/GoAds/internal/scheduler"
)

// Run starts the bot (blocking).
func Run(ctx context.Context) error {
	rt.Ctx = ctx
	cfg := config.Get()
	if cfg.Bot.Token == "" || cfg.Bot.Token == "YOUR_BOT_TOKEN" {
		return fmt.Errorf("bot.token not set in config.json")
	}

	b, err := tgbot.New(cfg.Bot.Token, tgbot.WithDefaultHandler(defaultHandler))
	if err != nil {
		return fmt.Errorf("bot.New: %w", err)
	}

	rt.TG = b
	rt.JobMgr = jobs.New(b, cfg.Bot.SuperAdminIDs)

	registerBasicCommands(b)
	registerReplyButtons(b)
	registerCallbackHandlers(b)

	log.Println("🤖 Bot started — waiting for updates")

	// Restore schedule from config
	if err := scheduler.Restore(rt.Ctx, defaultSchedulerCallback); err != nil {
		log.Printf("scheduler restore: %v", err)
	}

	// Start proxy auto-maintenance (12h cycle)
	startProxyMaintenance(rt.Ctx, b)

	b.Start(ctx)
	return nil
}

// ═══════════════════════════════════════════════════════════
// Registration
// ═══════════════════════════════════════════════════════════

func registerBasicCommands(b *tgbot.Bot) {
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "/start", tgbot.MatchTypeExact, requireAuth(handleStart))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "/menu", tgbot.MatchTypeExact, requireAuth(handleMenu))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "/cancel", tgbot.MatchTypeExact, requireAuth(handleCancel))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "/status", tgbot.MatchTypeExact, requireAuth(handleStatus))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "/progress", tgbot.MatchTypeExact, requireAuth(handleProgress))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "/run", tgbot.MatchTypeExact, requireAuth(handleRunWatcher))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "/stop", tgbot.MatchTypeExact, requireAuth(handleStopWatcher))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "/addchannel", tgbot.MatchTypePrefix, requireAuth(handleAddChannel))
}

func registerReplyButtons(b *tgbot.Bot) {
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "☰ Menu", tgbot.MatchTypeExact, requireAuth(handleMenu))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "📊 Status", tgbot.MatchTypeExact, requireAuth(handleStatus))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "📊 My Status", tgbot.MatchTypeExact, requireAuth(handleMyStatus))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "📊 My Quota", tgbot.MatchTypeExact, requireAuth(handleQuotaOwnReply))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "📈 My Stats", tgbot.MatchTypeExact, requireAuth(handleStatsMyReply))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "🔐 Create Session", tgbot.MatchTypeExact, requireAuth(handleSessionAdd))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "▶️ Run Watcher", tgbot.MatchTypeExact, requireAuth(handleRunWatcher))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "🛑 Stop Watcher", tgbot.MatchTypeExact, requireAuth(handleStopWatcher))
	b.RegisterHandler(tgbot.HandlerTypeMessageText, "🔍 Proxy Check", tgbot.MatchTypeExact, requireAuth(handleProxyMenu))
}

func registerCallbackHandlers(b *tgbot.Bot) {
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "menu_back", tgbot.MatchTypeExact, requireAuth(handleCallbackMenu))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "menu_open", tgbot.MatchTypeExact, requireAuth(handleCallbackMenu))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "close_menu", tgbot.MatchTypeExact, requireAuth(handleCloseMenu))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "cancel", tgbot.MatchTypeExact, requireAuth(handleCallbackCancel))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "noop", tgbot.MatchTypeExact, requireAuth(handleNoop))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "proxy_upload", tgbot.MatchTypeExact, requireAuth(handleProxyUpload))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "proxy_pool", tgbot.MatchTypeExact, requireAuth(handleProxyPool))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "proxy_reassign", tgbot.MatchTypeExact, requireAuth(handleProxyReassign))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "proxy_reassign_do", tgbot.MatchTypeExact, requireAuth(handleProxyReassignDo))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "proxy_check_all", tgbot.MatchTypeExact, requireAuth(handleProxyCheckAll))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "proxy_maintenance", tgbot.MatchTypeExact, requireAuth(handleProxyMaintenanceManual))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "proxy_menu", tgbot.MatchTypeExact, requireAuth(handleProxyMenu))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "menu_proxy", tgbot.MatchTypeExact, requireAuth(handleProxyMenu))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "sessions_all", tgbot.MatchTypeExact, requireAuth(handleSessionsAllCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "sessions_my", tgbot.MatchTypeExact, requireAuth(handleSessionsMyCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "dead_session_check", tgbot.MatchTypeExact, requireAuth(handleDeadSessionCheck))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "sess_clean_check", tgbot.MatchTypeExact, requireAuth(handleSessCleanCheck))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "sess_clean_do", tgbot.MatchTypeExact, requireAuth(handleSessCleanDo))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbSessionsAllPage, tgbot.MatchTypePrefix, requireAuth(handleSessionsAllPage))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbSessionsMyPage, tgbot.MatchTypePrefix, requireAuth(handleSessionsMyPage))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbSessViewPrefix, tgbot.MatchTypePrefix, requireAuth(handleSessViewCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbSessDelConfirm, tgbot.MatchTypePrefix, requireAuth(handleSessDeleteConfirmCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbSessDelDo, tgbot.MatchTypePrefix, requireAuth(handleSessDeleteDoCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "menu_stats", tgbot.MatchTypeExact, requireAuth(handleStatsMenu))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "menu_sessions", tgbot.MatchTypeExact, requireAuth(handleSessionsMenu))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "menu_channels", tgbot.MatchTypeExact, requireAuth(handleChannelsMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "channels_view", tgbot.MatchTypeExact, requireAuth(handleChannelsViewCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "add_channel", tgbot.MatchTypeExact, requireAuth(handleAddChannelPromptCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbChDelDoPrefix, tgbot.MatchTypePrefix, requireAuth(handleChannelDeleteDoCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbChDelPrefix, tgbot.MatchTypePrefix, requireAuth(handleChannelDeleteConfirmCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "menu_data", tgbot.MatchTypeExact, requireAuth(handleDataMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "backup_download", tgbot.MatchTypeExact, requireAuth(handleBackupDownloadCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "export_csv", tgbot.MatchTypeExact, requireAuth(handleExportCSVCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "backup_import", tgbot.MatchTypeExact, requireAuth(handleBackupImportPromptCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "accounts_manage", tgbot.MatchTypeExact, requireAuth(handleAccountsManageCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbAccPagePrefix, tgbot.MatchTypePrefix, requireAuth(handleAccountsPage))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbAccViewPrefix, tgbot.MatchTypePrefix, requireAuth(handleAccountViewCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbAccDelDoPrefix, tgbot.MatchTypePrefix, requireAuth(handleAccountDeleteDoCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbAccDelConfirmPrefix, tgbot.MatchTypePrefix, requireAuth(handleAccountDeleteConfirmCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbAccTransferDoPrefix, tgbot.MatchTypePrefix, requireAuth(handleAccountTransferDoCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbAccTransferPrefix, tgbot.MatchTypePrefix, requireAuth(handleAccountTransferPromptCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "menu_schedule", tgbot.MatchTypeExact, requireAuth(handleScheduleMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "schedule_1h", tgbot.MatchTypeExact, requireAuth(handleSchedule1h))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "schedule_2h", tgbot.MatchTypeExact, requireAuth(handleSchedule2h))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "schedule_3h", tgbot.MatchTypeExact, requireAuth(handleSchedule3h))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "schedule_4h", tgbot.MatchTypeExact, requireAuth(handleSchedule4h))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "schedule_start", tgbot.MatchTypeExact, requireAuth(handleScheduleStartCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "schedule_stop", tgbot.MatchTypeExact, requireAuth(handleScheduleStopCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "config_menu", tgbot.MatchTypeExact, requireAuth(handleConfigMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "toggle_join", tgbot.MatchTypeExact, requireAuth(handleToggleJoinCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "toggle_ads", tgbot.MatchTypeExact, requireAuth(handleToggleAdsCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "view_pct_menu", tgbot.MatchTypeExact, requireAuth(handleViewPctMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbViewPctPrefix, tgbot.MatchTypePrefix, requireAuth(handleViewPctSetCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "react_pct_menu", tgbot.MatchTypeExact, requireAuth(handleReactPctMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbReactPctPrefix, tgbot.MatchTypePrefix, requireAuth(handleReactPctSetCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "ads_click_menu", tgbot.MatchTypeExact, requireAuth(handleAdsClickMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "share_pct_menu", tgbot.MatchTypeExact, requireAuth(handleSharePctMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbSharePctPrefix, tgbot.MatchTypePrefix, requireAuth(handleSharePctSetCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "toggle_share", tgbot.MatchTypeExact, requireAuth(handleToggleShareCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbAdsClickPrefix, tgbot.MatchTypePrefix, requireAuth(handleAdsClickSetCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "post_count_menu", tgbot.MatchTypeExact, requireAuth(handlePostCountMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "pc_custom", tgbot.MatchTypeExact, requireAuth(handlePostCountCustomCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbPostCountPrefix, tgbot.MatchTypePrefix, requireAuth(handlePostCountSetCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "concurrency_menu", tgbot.MatchTypeExact, requireAuth(handleConcurrencyMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbConcurrencyPrefix, tgbot.MatchTypePrefix, requireAuth(handleConcurrencySetCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "users_menu", tgbot.MatchTypeExact, requireAuth(handleUsersMenuCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "user_add", tgbot.MatchTypeExact, requireAuth(handleUserAdd))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "admin_add", tgbot.MatchTypeExact, requireAuth(handleAdminAdd))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbUsersPagePrefix, tgbot.MatchTypePrefix, requireAuth(handleUsersPage))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbUserInfoPrefix, tgbot.MatchTypePrefix, requireAuth(handleUserInfoCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbUserDelDoPrefix, tgbot.MatchTypePrefix, requireAuth(handleUserDeleteDoCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbUserDelPrefix, tgbot.MatchTypePrefix, requireAuth(handleUserDeleteConfirmCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbPromotePrefix, tgbot.MatchTypePrefix, requireAuth(handlePromoteCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbDemotePrefix, tgbot.MatchTypePrefix, requireAuth(handleDemoteCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "quota_own", tgbot.MatchTypeExact, requireAuth(handleQuotaOwnCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "quota_overview", tgbot.MatchTypeExact, requireAuth(handleQuotaOverviewCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbQuotaEditPrefix, tgbot.MatchTypePrefix, requireAuth(handleQuotaEditCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbQuotaSetPrefix, tgbot.MatchTypePrefix, requireAuth(handleQuotaSetCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbQuotaCustomPrefix, tgbot.MatchTypePrefix, requireAuth(handleQuotaCustomCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "stats_my", tgbot.MatchTypeExact, requireAuth(handleStatsMyCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "stats_all", tgbot.MatchTypeExact, requireAuth(handleStatsAllCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "stats_channels_summary", tgbot.MatchTypeExact, requireAuth(handleStatsChannelsSummaryCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbStatsChannelsPrefix, tgbot.MatchTypePrefix, requireAuth(handleStatsChannelsPage))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "stats_channels", tgbot.MatchTypeExact, requireAuth(handleStatsChannelsCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, cbStatsAdsJoinPrefix, tgbot.MatchTypePrefix, requireAuth(handleStatsAdsJoinPage))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "stats_adsjoin", tgbot.MatchTypeExact, requireAuth(handleStatsAdsJoinCallback))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "session_add", tgbot.MatchTypeExact, requireAuth(handleSessionAdd))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "run_watcher", tgbot.MatchTypeExact, requireAuth(handleRunWatcher))
	b.RegisterHandler(tgbot.HandlerTypeCallbackQueryData, "stop_watcher", tgbot.MatchTypeExact, requireAuth(handleStopWatcher))
}

// ═══════════════════════════════════════════════════════════
// Auth wrapper
// ═══════════════════════════════════════════════════════════

func requireAuth(handler tgbot.HandlerFunc) tgbot.HandlerFunc {
	return func(ctx context.Context, b *tgbot.Bot, update *models.Update) {
		if !ensureUserRegistered(ctx, b, update) {
			return
		}
		if from := userFromUpdate(update); from != nil {
			_ = db.TouchUser(strconv.FormatInt(from.ID, 10))
		}
		handler(ctx, b, update)
	}
}

// ✅ Fix: CallbackQuery.From is models.User (value), not *models.User
func userFromUpdate(update *models.Update) *models.User {
	if update.Message != nil && update.Message.From != nil {
		return update.Message.From
	}
	if update.CallbackQuery != nil {
		u := update.CallbackQuery.From
		return &u
	}
	return nil
}

// ✅ Fix: extract accessible Message from MaybeInaccessibleMessage
func cbMsg(update *models.Update) *models.Message {
	if update.CallbackQuery == nil {
		return nil
	}
	return update.CallbackQuery.Message.Message
}

func ensureUserRegistered(ctx context.Context, b *tgbot.Bot, update *models.Update) bool {
	from := userFromUpdate(update)
	if from == nil {
		return false
	}
	idStr := strconv.FormatInt(from.ID, 10)

	if u, _ := db.GetUser(idStr); u != nil {
		// ✅ Config superadmin upgrade (if config says superadmin but DB says user)
		if u.Role != "superadmin" {
			cfg := config.Get()
			for _, id := range cfg.Bot.SuperAdminIDs {
				if id == from.ID {
					logErr(db.UpdateUserRole(idStr, "superadmin"), "UpdateUserRole")
					logErr(db.UpdateUserQuota(idStr, -1), "UpdateUserQuota")
					log.Printf("upgraded to superadmin: %s", idStr)
					break
				}
			}
		}
		return true
	}

	cfg := config.Get()
	for _, id := range cfg.Bot.SuperAdminIDs {
		if id == from.ID {
			logErr(db.InsertUser(idStr, from.Username, from.FirstName, from.LastName, "superadmin", -1, "config"), "InsertUser")
			log.Printf("auto-registered superadmin: %s", idStr)
			return true
		}
	}
	for _, id := range cfg.Bot.AdminIDs {
		if id == from.ID {
			logErr(db.InsertUser(idStr, from.Username, from.FirstName, from.LastName, "admin", -1, "config"), "InsertUser")
			log.Printf("auto-registered admin: %s", idStr)
			return true
		}
	}

	if update.Message != nil {
		_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "⛔ User မဟုတ်ပါ\n\nSuper Admin ကို ဆက်သွယ်ပါ။",
		})
	} else if update.CallbackQuery != nil {
		_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            "⛔ User မဟုတ်ပါ",
			ShowAlert:       true,
		})
	}
	return false
}

// ═══════════════════════════════════════════════════════════
// Basic Command Handlers
// ═══════════════════════════════════════════════════════════

func handleStart(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.From == nil {
		return
	}
	ClearState(strconv.FormatInt(update.Message.From.ID, 10))

	userID := strconv.FormatInt(update.Message.From.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil {
		return
	}
	name := update.Message.From.FirstName
	if name == "" {
		name = "User"
	}

	_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        fmt.Sprintf("🤖 <b>TG ADS WATCHER v5</b>\n\nမင်္ဂလာပါ <b>%s</b>!\n👤 Role: <b>%s</b>\n💾 DB: SQLite", name, user.Role),
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: ReplyKeyboardFor(user.Role),
	})
	_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        "🤖 <b>Main Menu</b>\n\nအောက်မှ ရွေးပါ 👇",
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: InlineMenuFor(user.Role),
	})
}

func handleMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	ClearState(strconv.FormatInt(from.ID, 10))
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil {
		return
	}

	if update.Message != nil {
		_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID:      update.Message.Chat.ID,
			Text:        "🤖 <b>Menu</b>",
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: InlineMenuFor(user.Role),
		})
	} else if update.CallbackQuery != nil {
		answerCb(ctx, b, update)
		editOrSend(ctx, b, update, "🤖 <b>Menu</b>", InlineMenuFor(user.Role))
	}
}

func handleCancel(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.From == nil {
		return
	}
	userID := strconv.FormatInt(update.Message.From.ID, 10)
	ClearState(userID)
	user, _ := db.GetUser(userID)
	if user == nil {
		return
	}
	_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:      update.Message.Chat.ID,
		Text:        "❌ ပယ်ဖျက်ပြီး",
		ReplyMarkup: ReplyKeyboardFor(user.Role),
	})
}

func handleStatus(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		// ✅ Reply with error instead of silent ignore
		if update.Message != nil {
			sendText(ctx, b, update.Message.Chat.ID, "⛔ Admin သာ", nil)
		} else if update.CallbackQuery != nil {
			answerCbWithText(ctx, b, update, "⛔ Admin သာ")
		}
		return
	}

	accounts, _ := db.CountAccounts()
	channels, _ := db.ListChannels()
	users, _ := db.ListUsers()
	supers, _ := db.ListSuperAdmins()
	admins, _ := db.ListAdmins()
	activeRuns := 0
	if db.DB != nil {
		_ = db.DB.QueryRow(`SELECT COUNT(*) FROM runs WHERE status='running'`).Scan(&activeRuns)
	}

	text := fmt.Sprintf(
		"📊 <b>SYSTEM STATUS</b>\n\n"+
			"👤 Accounts: <b>%d</b>\n"+
			"📺 Channels: <b>%d</b>\n"+
			"👑 SuperAdmin: <b>%d</b> | Admin: <b>%d</b>\n"+
			"👥 Users: <b>%d</b>\n\n"+
			"⚡ Active runs: <b>%d</b>\n"+
			"💾 DB: SQLite WAL",
		accounts, len(channels), len(supers), len(admins)-len(supers), len(users), activeRuns,
	)

	if update.Message != nil {
		_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID:    update.Message.Chat.ID,
			Text:      text,
			ParseMode: models.ParseModeHTML,
		})
	} else if update.CallbackQuery != nil {
		answerCb(ctx, b, update)
		editOrSend(ctx, b, update, text, BackInline("menu_back"))
	}
}

func handleMyStatus(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.From == nil {
		return
	}
	userID := strconv.FormatInt(update.Message.From.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil {
		return
	}
	used, _ := db.CountByOwner(userID)
	qStr := "∞"
	if user.SessionQuota != -1 {
		qStr = strconv.Itoa(user.SessionQuota)
	}

	_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text: fmt.Sprintf(
			"📊 <b>MY STATUS</b>\n\n🆔 <code>%s</code>\n🎭 Role: <b>%s</b>\n📱 Sessions: <b>%d</b> / %s",
			userID, user.Role, used, qStr,
		),
		ParseMode: models.ParseModeHTML,
	})
}

func handleProgress(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	runs, _ := db.ListRuns(3)
	if len(runs) == 0 {
		_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "📊 No runs yet",
		})
		return
	}
	text := "📊 <b>RECENT RUNS</b>\n\n"
	for _, r := range runs {
		pct := 0
		if r.TotalItems > 0 {
			pct = int(float64(r.DoneItems) / float64(r.TotalItems) * 100)
		}
		icon := "🔄"
		switch r.Status {
		case "completed":
			icon = "✅"
		case "stopped":
			icon = "🛑"
		case "failed":
			icon = "❌"
		}
		text += fmt.Sprintf("%s <b>#%d</b> %s\n   %d/%d (%d%%) · %s\n",
			icon, r.ID, r.Type, r.DoneItems, r.TotalItems, pct, r.Status)
		if r.Error != "" {
			text += fmt.Sprintf("   <i>%s</i>\n", truncate(r.Error, 60))
		}
		text += "\n"
	}
	_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
		ChatID:    update.Message.Chat.ID,
		Text:      text,
		ParseMode: models.ParseModeHTML,
	})
}

// ═══════════════════════════════════════════════════════════
// Callback Handlers
// ═══════════════════════════════════════════════════════════

func handleCallbackMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	ClearState(strconv.FormatInt(from.ID, 10))
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil {
		return
	}
	editOrSend(ctx, b, update, "🤖 <b>Menu</b>", InlineMenuFor(user.Role))
}

func handleCloseMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	deleteMessage(ctx, b, update)
}

func handleCallbackCancel(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	from := userFromUpdate(update)
	if from != nil {
		ClearState(strconv.FormatInt(from.ID, 10))
	}
	answerCbWithText(ctx, b, update, "❌")
	deleteMessage(ctx, b, update)
}

func handleNoop(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
}

// ═══════════════════════════════════════════════════════════
// Default Handler
// ═══════════════════════════════════════════════════════════

func defaultHandler(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery != nil {
		log.Printf("⚠️ unhandled callback: %s", update.CallbackQuery.Data)
		answerCb(ctx, b, update)
		return
	}
	if update.Message != nil && update.Message.From != nil && update.Message.Document != nil {
		userID := strconv.FormatInt(update.Message.From.ID, 10)
		state := GetState(userID)
		if state != nil && state.Action == "proxy_upload" {
			handleProxyDocument(ctx, b, update, state)
			return
		}
		if state != nil && state.Action == "import_sessions" {
			handleImportDocument(ctx, b, update, state)
			return
		}
		return
	}
	if update.Message == nil || update.Message.From == nil || update.Message.Text == "" {
		return
	}
	userID := strconv.FormatInt(update.Message.From.ID, 10)
	state := GetState(userID)
	if state == nil {
		return
	}
	if strings.HasPrefix(state.Action, "session_") {
		if handleSessionInput(ctx, b, update, state) {
			return
		}
	}
	if state.Action == "proxy_upload" {
		if handleProxyUploadInput(ctx, b, update, state) {
			return
		}
	}
	if state.Action == "await_user_target" {
		if handleUserTargetInput(ctx, b, update, state) {
			return
		}
	}
	if state.Action == "await_quota_value" {
		if handleQuotaInput(ctx, b, update, state) {
			return
		}
	}
	if state.Action == "await_post_count" {
		if handlePostCountInput(ctx, b, update, state) {
			return
		}
	}
	if state.Action == "await_channel" {
		if handleChannelInput(ctx, b, update, state) {
			return
		}
	}
	log.Printf("unhandled state text: user=%s action=%s", userID, state.Action)
}

// ═══════════════════════════════════════════════════════════
// Helpers
// ═══════════════════════════════════════════════════════════

func answerCb(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
	})
}

func answerCbWithText(ctx context.Context, b *tgbot.Bot, update *models.Update, text string) {
	if update.CallbackQuery == nil {
		return
	}
	_, _ = b.AnswerCallbackQuery(ctx, &tgbot.AnswerCallbackQueryParams{
		CallbackQueryID: update.CallbackQuery.ID,
		Text:            text,
	})
}

// ✅ Fix: use cbMsg helper instead of accessing CallbackQuery.Message.Chat directly
func editOrSend(ctx context.Context, b *tgbot.Bot, update *models.Update, text string, kb any) {
	if msg := cbMsg(update); msg != nil {
		_, err := b.EditMessageText(ctx, &tgbot.EditMessageTextParams{
			ChatID:      msg.Chat.ID,
			MessageID:   msg.ID,
			Text:        text,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: kb,
		})
		if err == nil {
			return
		}
	}
	var chatID int64
	if update.Message != nil {
		chatID = update.Message.Chat.ID
	} else if msg := cbMsg(update); msg != nil {
		chatID = msg.Chat.ID
	}
	if chatID != 0 {
		_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID:      chatID,
			Text:        text,
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: kb,
		})
	}
}

// ✅ Fix: use cbMsg helper
func deleteMessage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if msg := cbMsg(update); msg != nil {
		_, _ = b.DeleteMessage(ctx, &tgbot.DeleteMessageParams{
			ChatID:    msg.Chat.ID,
			MessageID: msg.ID,
		})
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}
