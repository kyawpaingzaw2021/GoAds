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

// handleQuotaOwn — user views own quota
func handleQuotaOwn(ctx context.Context, b *tgbot.Bot, update *models.Update) {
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

	used, _ := db.CountByOwner(userID)
	unlimited := user.Role == "admin" || user.Role == "superadmin" || user.SessionQuota == -1

	var sb strings.Builder
	sb.WriteString("📊 <b>MY QUOTA</b>\n\n")
	name := "ID:" + userID
	if user.Username != "" {
		name = "@" + user.Username
	} else if user.FirstName != "" {
		name = user.FirstName
	}
	sb.WriteString(fmt.Sprintf("👤 %s\n", name))
	sb.WriteString(fmt.Sprintf("🆔 <code>%s</code>\n\n", userID))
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
		if used >= q {
			sb.WriteString("\n\n🔴 Limit ပြည့်ပါပြီ — Admin ကို ဆက်သွယ်ပါ")
		} else if used >= q*8/10 {
			sb.WriteString("\n\n⚠️ Limit နီးပါပြီ")
		}
	}

	var rows [][]models.InlineKeyboardButton
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "📱 My Sessions", CallbackData: "sessions_my"},
	})
	if !unlimited {
		rows = append(rows, []models.InlineKeyboardButton{
			{Text: "🔐 Create Session", CallbackData: "session_add"},
		})
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "menu_back"},
	})

	editOrSend(ctx, b, update, sb.String(), &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// handleQuotaOverview — admin: all users + quota bars
func handleQuotaOverview(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	users, _ := db.ListUsers()
	if len(users) == 0 {
		editOrSend(ctx, b, update, "👥 <b>QUOTA OVERVIEW</b>\n\nUser မရှိ", BackInline("menu_back"))
		return
	}

	var sb strings.Builder
	sb.WriteString("📊 <b>QUOTA OVERVIEW</b>\n\n")

	var supers, admins, normals []*db.User
	for _, u := range users {
		switch u.Role {
		case "superadmin":
			supers = append(supers, u)
		case "admin":
			admins = append(admins, u)
		default:
			normals = append(normals, u)
		}
	}

	if len(supers) > 0 {
		sb.WriteString("👑 <b>SuperAdmins</b>\n")
		for _, u := range supers {
			name := userDisplayName(u)
			used, _ := db.CountByOwner(u.ID)
			sb.WriteString(fmt.Sprintf("  %s — <b>%d</b> sessions (∞)\n", name, used))
		}
		sb.WriteString("\n")
	}
	if len(admins) > 0 {
		sb.WriteString("🛡️ <b>Admins</b>\n")
		for _, u := range admins {
			name := userDisplayName(u)
			used, _ := db.CountByOwner(u.ID)
			sb.WriteString(fmt.Sprintf("  %s — <b>%d</b> sessions (∞)\n", name, used))
		}
		sb.WriteString("\n")
	}
	if len(normals) > 0 {
		sb.WriteString("👤 <b>Users</b>\n")
		for _, u := range normals {
			used, _ := db.CountByOwner(u.ID)
			q := u.SessionQuota
			pct := 0
			if q > 0 {
				pct = used * 100 / q
			}
			emoji := "🟢"
			if used >= q {
				emoji = "🔴"
			} else if used >= q*8/10 {
				emoji = "⚠️"
			}
			name := userDisplayName(u)
			sb.WriteString(fmt.Sprintf("  %s %s — %d/%d (%d%%)\n", emoji, name, used, q, pct))
		}
	}

	var rows [][]models.InlineKeyboardButton
	if len(normals) > 0 {
		var row []models.InlineKeyboardButton
		maxBtn := len(normals)
		if maxBtn > 5 {
			maxBtn = 5
		}
		for _, u := range normals[:maxBtn] {
			short := userDisplayName(u)
			if len(short) > 12 {
				short = short[:12]
			}
			row = append(row, models.InlineKeyboardButton{
				Text:         short,
				CallbackData: cbQuotaEditPrefix + u.ID,
			})
		}
		if len(row) > 0 {
			rows = append(rows, row)
		}
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "menu_back"},
	})

	editOrSend(ctx, b, update, sb.String(), &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// handleQuotaEdit — show edit options for a user
func handleQuotaEdit(ctx context.Context, b *tgbot.Bot, update *models.Update, targetID string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	admin, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if admin == nil || (admin.Role != "admin" && admin.Role != "superadmin") {
		return
	}

	u, _ := db.GetUser(targetID)
	if u == nil {
		editOrSend(ctx, b, update, "❌ User မတွေ့ပါ", BackInline("users_menu"))
		return
	}
	if u.Role != "user" {
		answerCbWithText(ctx, b, update, "ℹ️ Admin unlimited — edit မလို")
		return
	}

	current := u.SessionQuota
	used, _ := db.CountByOwner(targetID)
	name := userDisplayName(u)

	text := fmt.Sprintf(
		"✏️ <b>EDIT QUOTA — %s</b>\n\n"+
			"📊 Used: <b>%d</b>\n"+
			"📊 Quota: <b>%s</b>",
		name, used, quotaStr(current),
	)

	// Preset buttons
	presets := []int{10, 20, 30, 50, 100, -1}
	var row []models.InlineKeyboardButton
	var rows [][]models.InlineKeyboardButton
	for _, p := range presets {
		label := strconv.Itoa(p)
		if p == -1 {
			label = "∞"
		}
		if current == p {
			label = "✅ " + label
		}
		row = append(row, models.InlineKeyboardButton{
			Text:         label,
			CallbackData: fmt.Sprintf("quota_set_%s_%d", targetID, p),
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
		{Text: "✏️ Custom", CallbackData: "quota_custom_" + targetID},
	})
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: cbUserInfoPrefix + targetID},
	})

	editOrSend(ctx, b, update, text, &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// handleQuotaSet — set preset value
func handleQuotaSet(ctx context.Context, b *tgbot.Bot, update *models.Update, targetID string, value int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	adminID := strconv.FormatInt(from.ID, 10)
	admin, _ := db.GetUser(adminID)
	if admin == nil || (admin.Role != "admin" && admin.Role != "superadmin") {
		return
	}

	if value != -1 && (value < 1 || value > 9999) {
		answerCbWithText(ctx, b, update, "❌ 1-9999 or -1")
		return
	}

	if err := db.UpdateUserQuota(targetID, value); err != nil {
		answerCbWithText(ctx, b, update, "❌ Error")
		return
	}
	_ = db.Audit("quota_set", adminID, map[string]any{"target": targetID, "value": value})

	// Show updated edit screen
	handleQuotaEdit(ctx, b, update, targetID)
}

// handleQuotaCustom — prompt for custom value
func handleQuotaCustom(ctx context.Context, b *tgbot.Bot, update *models.Update, targetID string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	adminID := strconv.FormatInt(from.ID, 10)
	admin, _ := db.GetUser(adminID)
	if admin == nil || (admin.Role != "admin" && admin.Role != "superadmin") {
		return
	}

	u, _ := db.GetUser(targetID)
	if u == nil || u.Role != "user" {
		return
	}

	SetState(adminID, &State{
		Action:       "await_quota_value",
		TargetUserID: targetID,
	})

	text := fmt.Sprintf(
		"✏️ <b>Custom Quota</b>\n\n"+
			"👤 %s\n\n"+
			"Quota value (1-9999) or -1 (∞) ပို့ပါ\n\n"+
			"❌ /cancel",
		userDisplayName(u),
	)
	editOrSend(ctx, b, update, text, BackCancelInline(cbQuotaEditPrefix+targetID))
}

// handleQuotaInput — process custom quota input
func handleQuotaInput(ctx context.Context, b *tgbot.Bot, update *models.Update, state *State) bool {
	if update.Message == nil || update.Message.Text == "" {
		return false
	}
	adminID := strconv.FormatInt(update.Message.From.ID, 10)
	chatID := update.Message.Chat.ID
	text := strings.TrimSpace(update.Message.Text)

	v, err := strconv.Atoi(text)
	if err != nil || (v != -1 && (v < 1 || v > 9999)) {
		sendText(ctx, b, chatID, "❌ 1-9999 or -1 ပို့ပါ", nil)
		return true
	}

	if err := db.UpdateUserQuota(state.TargetUserID, v); err != nil {
		ClearState(adminID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ %s", err.Error()), nil)
		return true
	}
	_ = db.Audit("quota_set", adminID, map[string]any{"target": state.TargetUserID, "value": v})
	ClearState(adminID)

	sendText(ctx, b, chatID,
		fmt.Sprintf("✅ <code>%s</code> → <b>%s</b>", state.TargetUserID, quotaStr(v)),
		BackInline("users_menu"))
	return true
}

// ═══════════════════════════════════════════════════════════
// Helpers
// ═══════════════════════════════════════════════════════════

func quotaStr(v int) string {
	if v == -1 {
		return "∞"
	}
	return strconv.Itoa(v)
}

func userDisplayName(u *db.User) string {
	if u == nil {
		return "—"
	}
	if u.Username != "" {
		return "@" + u.Username
	}
	if u.FirstName != "" {
		return u.FirstName
	}
	return "ID:" + u.ID
}
