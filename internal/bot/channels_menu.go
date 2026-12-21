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

// handleChannelsMenu — channels main menu
func handleChannelsMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	channels, _ := db.ListChannels()
	text := fmt.Sprintf("📺 <b>CHANNELS (%d)</b>\n\nChannel list ကို စီမံပါ", len(channels))

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "📺 View All", CallbackData: "channels_view"}, {Text: "➕ Add", CallbackData: "add_channel"}},
			{{Text: "🔙 Back", CallbackData: "menu_back"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// handleChannelsView — list channels with delete buttons
func handleChannelsView(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	channels, _ := db.ListChannels()
	if len(channels) == 0 {
		kb := &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{{Text: "➕ Add Channel", CallbackData: "add_channel"}},
				{{Text: "🔙 Back", CallbackData: "menu_channels"}},
			},
		}
		editOrSend(ctx, b, update, "📺 <b>CHANNELS</b>\n\nChannel မရှိပါ", kb)
		return
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📺 <b>CHANNELS (%d)</b>\n\n", len(channels)))
	for i, ch := range channels {
		sb.WriteString(fmt.Sprintf("%d. <code>%s</code> — %s\n", i+1, ch.Name, ownerName(ch.OwnerID)))
	}

	var rows [][]models.InlineKeyboardButton
	for _, ch := range channels {
		short := ch.Name
		if len(short) > 22 {
			short = short[:20] + "…"
		}
		rows = append(rows, []models.InlineKeyboardButton{
			{Text: "❌ " + short, CallbackData: "ch_del_" + ch.Name},
		})
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "➕ Add Channel", CallbackData: "add_channel"},
	})
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "menu_channels"},
	})

	editOrSend(ctx, b, update, sb.String(), &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// handleAddChannelPrompt — button-driven add (sets state)
func handleAddChannelPrompt(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	SetState(userID, &State{Action: "await_channel"})

	text := "📝 <b>Channel username ပို့ပါ</b>\n\n" +
		"ဥပမာ: <code>@durov</code>\n\n" +
		"❌ /cancel"
	editOrSend(ctx, b, update, text, BackCancelInline("menu_channels"))
}

// handleChannelInput — process state-based channel input
func handleChannelInput(ctx context.Context, b *tgbot.Bot, update *models.Update, state *State) bool {
	if update.Message == nil || update.Message.Text == "" {
		return false
	}
	userID := strconv.FormatInt(update.Message.From.ID, 10)
	chatID := update.Message.Chat.ID
	text := strings.TrimSpace(update.Message.Text)

	// Normalize: prepend @ if missing
	if !strings.HasPrefix(text, "@") {
		text = "@" + text
	}

	// Validate length: 4-32 chars after @
	if len(text) < 5 || len(text) > 33 {
		sendText(ctx, b, chatID, "❌ Username မမှန် — @xxx (4-32 chars)", nil)
		return true
	}

	// Validate characters
	for _, c := range text[1:] {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			sendText(ctx, b, chatID, "❌ Username မှာ letters, digits, underscore ပဲ ပါရမယ်", nil)
			return true
		}
	}

	// Existing check
	if existing, _ := db.FindChannel(text); existing != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("⏭️ <code>%s</code> ရှိပြီးသား", text), BackInline("menu_channels"))
		return true
	}

	// Insert
	if err := db.InsertChannel(text, userID); err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ %s", err.Error()), nil)
		return true
	}

	_ = db.Audit("channel_add", userID, map[string]any{"channel": text})
	ClearState(userID)

	all, _ := db.ListChannels()
	sendText(ctx, b, chatID,
		fmt.Sprintf("✅ <b>%s</b> ထည့်ပြီး\n📺 Total: <b>%d</b>", text, len(all)),
		BackInline("menu_channels"))
	return true
}

// handleChannelDeleteConfirm
func handleChannelDeleteConfirm(ctx context.Context, b *tgbot.Bot, update *models.Update, name string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	ch, _ := db.FindChannel(name)
	if ch == nil {
		editOrSend(ctx, b, update, "❌ Channel မတွေ့ပါ", BackInline("channels_view"))
		return
	}

	text := fmt.Sprintf("⚠️ <b>%s</b> ကို ဖျက်မည်\n\nOwner: %s\n\nသေချာပါသလား?",
		name, ownerName(ch.OwnerID))

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "✅ ဖျက်", CallbackData: "ch_del_do_" + name},
				{Text: "❌ ပယ်", CallbackData: "channels_view"},
			},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// handleChannelDeleteDo
func handleChannelDeleteDo(ctx context.Context, b *tgbot.Bot, update *models.Update, name string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	ch, _ := db.FindChannel(name)
	if ch == nil {
		editOrSend(ctx, b, update, "❌ Not found", BackInline("channels_view"))
		return
	}

	if err := db.DeleteChannel(name); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ %s", err.Error()), BackInline("channels_view"))
		return
	}
	_ = db.Audit("channel_del", userID, map[string]any{"channel": name})

	all, _ := db.ListChannels()
	text := fmt.Sprintf("✅ <b>%s</b> ဖျက်ပြီး\n📺 Total: <b>%d</b>", name, len(all))
	editOrSend(ctx, b, update, text, BackInline("channels_view"))
}
