package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/db"
)


// ═══════════════════════════════════════════════════════════
// from session_callbacks.go
// ═══════════════════════════════════════════════════════════

func handleSessionsAllCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleSessionsAll(ctx, b, update, 1)
}

func handleSessionsMyCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleSessionsMine(ctx, b, update, 1)
}

func handleSessionsAllPage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	data := update.CallbackQuery.Data
	pageStr := strings.TrimPrefix(data, cbSessionsAllPage)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	handleSessionsAll(ctx, b, update, page)
}

func handleSessionsMyPage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	data := update.CallbackQuery.Data
	pageStr := strings.TrimPrefix(data, cbSessionsMyPage)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	handleSessionsMine(ctx, b, update, page)
}

func handleSessViewCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	phone := strings.TrimPrefix(update.CallbackQuery.Data, cbSessViewPrefix)
	handleSessView(ctx, b, update, phone)
}

func handleSessDeleteConfirmCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	phone := strings.TrimPrefix(update.CallbackQuery.Data, cbSessDelConfirm)
	handleSessDeleteConfirm(ctx, b, update, phone)
}

func handleSessDeleteDoCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	phone := strings.TrimPrefix(update.CallbackQuery.Data, cbSessDelDo)
	handleSessDeleteDo(ctx, b, update, phone)
}

// ═══════════════════════════════════════════════════════════
// from user_callbacks.go
// ═══════════════════════════════════════════════════════════

func handleUsersMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleUsersMenu(ctx, b, update, 1)
}

func handleUsersPage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	pageStr := strings.TrimPrefix(update.CallbackQuery.Data, cbUsersPagePrefix)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	handleUsersMenu(ctx, b, update, page)
}

func handleUserInfoCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	targetID := strings.TrimPrefix(update.CallbackQuery.Data, cbUserInfoPrefix)
	handleUserInfo(ctx, b, update, targetID)
}

func handleUserDeleteConfirmCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	// "user_del_do_..." — skip
	if strings.HasPrefix(update.CallbackQuery.Data, cbUserDelDoPrefix) {
		return
	}
	targetID := strings.TrimPrefix(update.CallbackQuery.Data, cbUserDelPrefix)
	handleUserDeleteConfirm(ctx, b, update, targetID)
}

func handleUserDeleteDoCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	targetID := strings.TrimPrefix(update.CallbackQuery.Data, cbUserDelDoPrefix)
	handleUserDeleteDo(ctx, b, update, targetID)
}

func handlePromoteCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	targetID := strings.TrimPrefix(update.CallbackQuery.Data, cbPromotePrefix)
	handlePromote(ctx, b, update, targetID)
}

func handleDemoteCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	targetID := strings.TrimPrefix(update.CallbackQuery.Data, cbDemotePrefix)
	handleDemote(ctx, b, update, targetID)
}

// ═══════════════════════════════════════════════════════════
// from quota_callbacks.go
// ═══════════════════════════════════════════════════════════

func handleQuotaOwnCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleQuotaOwn(ctx, b, update)
}

func handleQuotaOverviewCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleQuotaOverview(ctx, b, update)
}

func handleQuotaEditCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	targetID := strings.TrimPrefix(update.CallbackQuery.Data, cbQuotaEditPrefix)
	handleQuotaEdit(ctx, b, update, targetID)
}

// handleQuotaSetCallback — parse "quota_set_<id>_<value>"
func handleQuotaSetCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	data := strings.TrimPrefix(update.CallbackQuery.Data, cbQuotaSetPrefix)
	// data = "<targetID>_<value>" — split at last "_"
	lastUnderscore := strings.LastIndex(data, "_")
	if lastUnderscore < 0 {
		return
	}
	targetID := data[:lastUnderscore]
	valueStr := data[lastUnderscore+1:]
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return
	}
	handleQuotaSet(ctx, b, update, targetID, value)
}

func handleQuotaCustomCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	targetID := strings.TrimPrefix(update.CallbackQuery.Data, cbQuotaCustomPrefix)
	handleQuotaCustom(ctx, b, update, targetID)
}

// handleQuotaOwnReply — for "📊 My Quota" reply button (sends new message, not edit)
func handleQuotaOwnReply(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.From == nil {
		return
	}
	userID := strconv.FormatInt(update.Message.From.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil {
		return
	}

	used, _ := db.CountByOwner(userID)
	unlimited := user.Role == "admin" || user.Role == "superadmin" || user.SessionQuota == -1

	var sb strings.Builder
	sb.WriteString("📊 <b>MY QUOTA</b>\n\n")
	sb.WriteString(fmt.Sprintf("🆔 <code>%s</code>\n", userID))
	sb.WriteString(fmt.Sprintf("%s %s\n\n", roleEmoji(user.Role), user.Role))

	if unlimited {
		sb.WriteString(fmt.Sprintf("♾️ <b>Unlimited</b>\n📱 Used: <b>%d</b>", used))
	} else {
		q := user.SessionQuota
		pct := 0
		if q > 0 {
			pct = used * 100 / q
		}
		filled := pct / 5
		if filled > 20 {
			filled = 20
		}
		bar := strings.Repeat("█", filled) + strings.Repeat("░", 20-filled)
		remaining := q - used
		if remaining < 0 {
			remaining = 0
		}
		sb.WriteString(fmt.Sprintf("📊 Used: <b>%d</b> / %d (%d%%)\n%s\n🟢 Remaining: <b>%d</b>",
			used, q, pct, bar, remaining))
	}

	sendText(ctx, b, update.Message.Chat.ID, sb.String(), BackInline("menu_back"))
}

// ═══════════════════════════════════════════════════════════
// from stats_callbacks.go
// ═══════════════════════════════════════════════════════════

func handleStatsMyCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleStatsMy(ctx, b, update)
}

func handleStatsAllCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleStatsAll(ctx, b, update)
}

func handleStatsChannelsCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleStatsChannels(ctx, b, update, 1)
}

func handleStatsChannelsPage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	pageStr := strings.TrimPrefix(update.CallbackQuery.Data, cbStatsChannelsPrefix)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	handleStatsChannels(ctx, b, update, page)
}

func handleStatsChannelsSummaryCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleStatsChannelsSummary(ctx, b, update)
}

func handleStatsAdsJoinCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleStatsAdsJoin(ctx, b, update, 1)
}

func handleStatsAdsJoinPage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	pageStr := strings.TrimPrefix(update.CallbackQuery.Data, cbStatsAdsJoinPrefix)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	handleStatsAdsJoin(ctx, b, update, page)
}

// handleStatsMyReply — for "📈 My Stats" reply button
func handleStatsMyReply(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.From == nil {
		return
	}
	userID := strconv.FormatInt(update.Message.From.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil {
		return
	}

	s, _ := db.StatsByOwner(userID)
	used, _ := db.CountByOwner(userID)

	var sb strings.Builder
	sb.WriteString("📈 <b>MY STATS</b>\n\n")
	sb.WriteString(fmt.Sprintf("📱 Sessions: <b>%d</b>\n\n", used))
	sb.WriteString(fmt.Sprintf("➕ Joined    : <b>%d</b>\n", s.Joined))
	sb.WriteString(fmt.Sprintf("📄 Views     : <b>%d</b>\n", s.Views))
	sb.WriteString(fmt.Sprintf("❤️ Reactions : <b>%d</b>\n", s.Reactions))
	sb.WriteString(fmt.Sprintf("📢 Ads View  : <b>%d</b>\n", s.AdsViewed))
	sb.WriteString(fmt.Sprintf("🖱️ Clicks    : <b>%d</b>\n", s.Clicks))
	sb.WriteString(fmt.Sprintf("📤 Shares    : <b>%d</b>\n", s.Shares))
	sb.WriteString(fmt.Sprintf("🔗 Ads Join  : <b>%d</b>", s.AdsJoined))

	var rows [][]models.InlineKeyboardButton
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "📺 Per-Channel", CallbackData: "stats_channels"},
		{Text: "🔗 Ads Join", CallbackData: "stats_adsjoin"},
	})
	if user.Role == "admin" || user.Role == "superadmin" {
		rows = append(rows, []models.InlineKeyboardButton{
			{Text: "📈 All Stats", CallbackData: "stats_all"},
		})
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "menu_back"},
	})

	sendText(ctx, b, update.Message.Chat.ID, sb.String(), &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// ═══════════════════════════════════════════════════════════
// from channel_callbacks.go
// ═══════════════════════════════════════════════════════════

func handleChannelsMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleChannelsMenu(ctx, b, update)
}

func handleChannelsViewCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleChannelsView(ctx, b, update)
}

func handleAddChannelPromptCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleAddChannelPrompt(ctx, b, update)
}

// handleChannelDeleteDoCallback — matches "ch_del_do_<name>"
func handleChannelDeleteDoCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	name := strings.TrimPrefix(update.CallbackQuery.Data, cbChDelDoPrefix)
	handleChannelDeleteDo(ctx, b, update, name)
}

// handleChannelDeleteConfirmCallback — matches "ch_del_<name>" (but not ch_del_do_)
func handleChannelDeleteConfirmCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	// Guard: skip if this is ch_del_do_
	if strings.HasPrefix(update.CallbackQuery.Data, cbChDelDoPrefix) {
		return
	}
	name := strings.TrimPrefix(update.CallbackQuery.Data, cbChDelPrefix)
	handleChannelDeleteConfirm(ctx, b, update, name)
}

// ═══════════════════════════════════════════════════════════
// from config_callbacks.go
// ═══════════════════════════════════════════════════════════

func handleConfigMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleConfigMenu(ctx, b, update)
}

func handleToggleJoinCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleToggleJoin(ctx, b, update)
}

func handleToggleAdsCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleToggleAds(ctx, b, update)
}

func handleViewPctMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleViewPctMenu(ctx, b, update)
}

func handleViewPctSetCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	nStr := strings.TrimPrefix(update.CallbackQuery.Data, cbViewPctPrefix)
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return
	}
	handleViewPctSet(ctx, b, update, n)
}

func handleReactPctMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleReactPctMenu(ctx, b, update)
}

func handleReactPctSetCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	nStr := strings.TrimPrefix(update.CallbackQuery.Data, cbReactPctPrefix)
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return
	}
	handleReactPctSet(ctx, b, update, n)
}

func handleAdsClickMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleAdsClickMenu(ctx, b, update)
}

func handleAdsClickSetCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	nStr := strings.TrimPrefix(update.CallbackQuery.Data, cbAdsClickPrefix)
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return
	}
	handleAdsClickSet(ctx, b, update, n)
}

func handlePostCountMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handlePostCountMenu(ctx, b, update)
}

func handlePostCountSetCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	nStr := strings.TrimPrefix(update.CallbackQuery.Data, cbPostCountPrefix)
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return
	}
	handlePostCountSet(ctx, b, update, n)
}

func handlePostCountCustomCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handlePostCountCustom(ctx, b, update)
}

func handleConcurrencyMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleConcurrencyMenu(ctx, b, update)
}

func handleConcurrencySetCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	nStr := strings.TrimPrefix(update.CallbackQuery.Data, cbConcurrencyPrefix)
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return
	}
	handleConcurrencySet(ctx, b, update, n)
}

// ═══════════════════════════════════════════════════════════
// from data_callbacks.go
// ═══════════════════════════════════════════════════════════

func handleDataMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleDataMenu(ctx, b, update)
}

func handleBackupDownloadCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleBackupDownload(ctx, b, update)
}

func handleExportCSVCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleExportCSV(ctx, b, update)
}

func handleBackupImportPromptCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleBackupImportPrompt(ctx, b, update)
}

func handleAccountsManageCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleAccountsManage(ctx, b, update, 1)
}

func handleAccountsPage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	pageStr := strings.TrimPrefix(update.CallbackQuery.Data, cbAccPagePrefix)
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}
	handleAccountsManage(ctx, b, update, page)
}

func handleAccountViewCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	phone := strings.TrimPrefix(update.CallbackQuery.Data, cbAccViewPrefix)
	handleAccountView(ctx, b, update, phone)
}

func handleAccountDeleteConfirmCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	if strings.HasPrefix(update.CallbackQuery.Data, cbAccDelDoPrefix) {
		return
	}
	phone := strings.TrimPrefix(update.CallbackQuery.Data, cbAccDelConfirmPrefix)
	handleAccountDeleteConfirm(ctx, b, update, phone)
}

func handleAccountDeleteDoCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	phone := strings.TrimPrefix(update.CallbackQuery.Data, cbAccDelDoPrefix)
	handleAccountDeleteDo(ctx, b, update, phone)
}

func handleAccountTransferPromptCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	if strings.HasPrefix(update.CallbackQuery.Data, cbAccTransferDoPrefix) {
		return
	}
	phone := strings.TrimPrefix(update.CallbackQuery.Data, cbAccTransferPrefix)
	handleAccountTransferPrompt(ctx, b, update, phone)
}

// handleAccountTransferDoCallback — "acc_transfer_do_<phone>_<userID>"
func handleAccountTransferDoCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	data := strings.TrimPrefix(update.CallbackQuery.Data, cbAccTransferDoPrefix)
	// phone_userID — split at last underscore
	lastUnderscore := strings.LastIndex(data, "_")
	if lastUnderscore < 0 {
		return
	}
	phone := data[:lastUnderscore]
	toUserID := data[lastUnderscore+1:]
	handleAccountTransferDo(ctx, b, update, phone, toUserID)
}


// ═══════════════════════════════════════════════════════════
// Share pct callbacks
// ═══════════════════════════════════════════════════════════

func handleSharePctMenuCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleSharePctMenu(ctx, b, update)
}

func handleSharePctSetCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.CallbackQuery == nil {
		return
	}
	nStr := strings.TrimPrefix(update.CallbackQuery.Data, cbSharePctPrefix)
	n, err := strconv.Atoi(nStr)
	if err != nil {
		return
	}
	handleSharePctSet(ctx, b, update, n)
}

func handleToggleShareCallback(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleToggleShare(ctx, b, update)
}
