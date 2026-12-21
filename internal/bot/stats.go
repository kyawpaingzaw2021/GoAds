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

const statsPageSize = 5

// handleStatsMenu — stats main menu
func handleStatsMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil {
		return
	}

	text := "📊 <b>STATS</b>\n\nကြည့်ချင်တာ ရွေးပါ 👇"
	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "📈 All Stats", CallbackData: "stats_all"}, {Text: "📺 Per-Channel", CallbackData: "stats_channels"}},
			{{Text: "🔗 Ads Join", CallbackData: "stats_adsjoin"}},
			{{Text: "🔙 Back", CallbackData: "menu_back"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// handleStatsMy — user's own stats
func handleStatsMy(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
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
	})
	rows = append(rows, []models.InlineKeyboardButton{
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

	editOrSend(ctx, b, update, sb.String(), &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// handleStatsAll — all stats (admin)
func handleStatsAll(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	s, _ := db.StatsAll()

	var sb strings.Builder
	sb.WriteString("📈 <b>ALL STATS</b>\n\n")
	sb.WriteString(fmt.Sprintf("➕ Joined    : <b>%d</b>\n", s.Joined))
	sb.WriteString(fmt.Sprintf("📄 Views     : <b>%d</b>\n", s.Views))
	sb.WriteString(fmt.Sprintf("❤️ Reactions : <b>%d</b>\n", s.Reactions))
	sb.WriteString(fmt.Sprintf("📢 Ads View  : <b>%d</b>\n", s.AdsViewed))
	sb.WriteString(fmt.Sprintf("🖱️ Clicks    : <b>%d</b>\n", s.Clicks))
	sb.WriteString(fmt.Sprintf("📤 Shares    : <b>%d</b>\n", s.Shares))
	sb.WriteString(fmt.Sprintf("🔗 Ads Join  : <b>%d</b>", s.AdsJoined))

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "📺 Per-Channel", CallbackData: "stats_channels"}},
			{{Text: "🔗 Ads Join", CallbackData: "stats_adsjoin"}},
			{{Text: "🔙 Back", CallbackData: "menu_stats"}},
		},
	}
	editOrSend(ctx, b, update, sb.String(), kb)
}

// handleStatsChannels — per-channel (paginated)
func handleStatsChannels(ctx context.Context, b *tgbot.Bot, update *models.Update, page int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil {
		return
	}

	all, _ := db.StatsByChannel()
	if len(all) == 0 {
		editOrSend(ctx, b, update, "📺 <b>PER-CHANNEL</b>\n\nStats မရှိ", BackInline("menu_stats"))
		return
	}

	total := len(all)
	pages := (total + statsPageSize - 1) / statsPageSize
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * statsPageSize
	end := start + statsPageSize
	if end > total {
		end = total
	}
	slice := all[start:end]

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📺 <b>PER-CHANNEL (%d)</b>  Page %d/%d\n\n", total, page, pages))
	for i, s := range slice {
		n := start + i + 1
		sb.WriteString(fmt.Sprintf("<b>%d. %s</b>\n", n, s.Channel))
		sb.WriteString(fmt.Sprintf("   ➕ %d  📄 %d  ❤️ %d\n", s.Joined, s.Views, s.Reactions))
		sb.WriteString(fmt.Sprintf("   📢 %d  🖱️ %d  🔗 %d\n\n", s.AdsViewed, s.Clicks, s.AdsJoined))
	}

	var rows [][]models.InlineKeyboardButton
	if pages > 1 {
		var nav []models.InlineKeyboardButton
		if page > 1 {
			nav = append(nav, models.InlineKeyboardButton{Text: "◀️", CallbackData: fmt.Sprintf("stats_channels_%d", page-1)})
		}
		nav = append(nav, models.InlineKeyboardButton{Text: fmt.Sprintf("%d/%d", page, pages), CallbackData: "noop"})
		if page < pages {
			nav = append(nav, models.InlineKeyboardButton{Text: "▶️", CallbackData: fmt.Sprintf("stats_channels_%d", page+1)})
		}
		rows = append(rows, nav)
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "📊 Summary", CallbackData: "stats_channels_summary"},
	})
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "menu_stats"},
	})

	editOrSend(ctx, b, update, sb.String(), &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// handleStatsChannelsSummary — aggregated summary
func handleStatsChannelsSummary(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil {
		return
	}

	all, _ := db.StatsByChannel()
	if len(all) == 0 {
		editOrSend(ctx, b, update, "📺 Stats မရှိ", BackInline("menu_stats"))
		return
	}

	var tot db.StatsDelta
	for _, s := range all {
		tot.Joined += s.Joined
		tot.Views += s.Views
		tot.Reactions += s.Reactions
		tot.AdsViewed += s.AdsViewed
		tot.Clicks += s.Clicks
		tot.AdsJoined += s.AdsJoined
	}
	n := len(all)
	avgViews := 0
	avgReacts := 0
	if n > 0 {
		avgViews = tot.Views / n
		avgReacts = tot.Reactions / n
	}

	text := fmt.Sprintf(
		"📊 <b>CHANNEL SUMMARY</b>\n\n📺 Channels: <b>%d</b>\n\n"+
			"➕ %d  📄 %d  ❤️ %d\n"+
			"📢 %d  🖱️ %d  🔗 %d\n\n"+
			"📊 Avg/channel:\n   Views: <b>%d</b>\n   Reactions: <b>%d</b>",
		n, tot.Joined, tot.Views, tot.Reactions, tot.AdsViewed, tot.Clicks, tot.AdsJoined,
		avgViews, avgReacts,
	)

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "📺 Per-Channel", CallbackData: "stats_channels"}},
			{{Text: "🔙 Back", CallbackData: "menu_stats"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// handleStatsAdsJoin — per-channel ads join (paginated)
func handleStatsAdsJoin(ctx context.Context, b *tgbot.Bot, update *models.Update, page int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil {
		return
	}

	all, _ := db.StatsByChannel()
	if len(all) == 0 {
		editOrSend(ctx, b, update, "🔗 <b>ADS JOIN</b>\n\nဒေတာ မရှိ", BackInline("menu_stats"))
		return
	}

	// Grand total
	grand := 0
	for _, s := range all {
		grand += s.AdsJoined
	}

	total := len(all)
	pages := (total + statsPageSize - 1) / statsPageSize
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * statsPageSize
	end := start + statsPageSize
	if end > total {
		end = total
	}
	slice := all[start:end]

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🔗 <b>ADS JOIN (%d)</b>  Page %d/%d\n\n", total, page, pages))
	sb.WriteString(fmt.Sprintf("<b>GRAND TOTAL:</b> <b>%d</b>\n\n", grand))
	for i, s := range slice {
		n := start + i + 1
		sb.WriteString(fmt.Sprintf("<b>%d. %s</b>\n   🔗 %d\n\n", n, s.Channel, s.AdsJoined))
	}

	var rows [][]models.InlineKeyboardButton
	if pages > 1 {
		var nav []models.InlineKeyboardButton
		if page > 1 {
			nav = append(nav, models.InlineKeyboardButton{Text: "◀️", CallbackData: fmt.Sprintf("stats_adsjoin_%d", page-1)})
		}
		nav = append(nav, models.InlineKeyboardButton{Text: fmt.Sprintf("%d/%d", page, pages), CallbackData: "noop"})
		if page < pages {
			nav = append(nav, models.InlineKeyboardButton{Text: "▶️", CallbackData: fmt.Sprintf("stats_adsjoin_%d", page+1)})
		}
		rows = append(rows, nav)
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔄 Refresh", CallbackData: "stats_adsjoin"},
	})
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "menu_stats"},
	})

	editOrSend(ctx, b, update, sb.String(), &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}
