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

const usersPageSize = 10

// handleUsersMenu — users list (paginated)
func handleUsersMenu(ctx context.Context, b *tgbot.Bot, update *models.Update, page int) {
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
		kb := &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{{Text: "➕ Add User", CallbackData: "user_add"}, {Text: "👑 Add Admin", CallbackData: "admin_add"}},
				{{Text: "🔙 Back", CallbackData: "menu_back"}},
			},
		}
		editOrSend(ctx, b, update, "👥 <b>USERS</b>\n\nUser မရှိပါ", kb)
		return
	}

	total := len(users)
	pages := (total + usersPageSize - 1) / usersPageSize
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * usersPageSize
	end := start + usersPageSize
	if end > total {
		end = total
	}
	slice := users[start:end]

	// Role counts
	supers, admins, normals := 0, 0, 0
	for _, u := range users {
		switch u.Role {
		case "superadmin":
			supers++
		case "admin":
			admins++
		default:
			normals++
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("👥 <b>USERS (%d)</b>  Page %d/%d\n\n", total, page, pages))
	sb.WriteString(fmt.Sprintf("👑 Super: %d  🛡️ Admin: %d  👤 User: %d\n\n", supers, admins, normals))

	for i, u := range slice {
		n := start + i + 1
		name := "ID:" + u.ID
		if u.Username != "" {
			name = "@" + u.Username
		} else if u.FirstName != "" {
			name = u.FirstName
		}
		used, _ := db.CountByOwner(u.ID)
		quotaStr := "∞"
		if u.Role != "admin" && u.Role != "superadmin" && u.SessionQuota != -1 {
			quotaStr = strconv.Itoa(u.SessionQuota)
		}
		sb.WriteString(fmt.Sprintf("%d. %s <b>%s</b>\n   🆔 <code>%s</code> · 📱 %d/%s\n",
			n, roleEmoji(u.Role), name, u.ID, used, quotaStr))
	}

	// Buttons
	var rows [][]models.InlineKeyboardButton
	var row []models.InlineKeyboardButton
	for _, u := range slice {
		name := "ID:" + u.ID
		if u.Username != "" {
			name = "@" + u.Username
		} else if u.FirstName != "" {
			name = u.FirstName
		}
		short := name
		if len(short) > 14 {
			short = short[:12] + "…"
		}
		row = append(row, models.InlineKeyboardButton{
			Text:         roleEmoji(u.Role) + " " + short,
			CallbackData: cbUserInfoPrefix + u.ID,
		})
		if len(row) == 2 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}

	if pages > 1 {
		var nav []models.InlineKeyboardButton
		if page > 1 {
			nav = append(nav, models.InlineKeyboardButton{Text: "◀️", CallbackData: fmt.Sprintf("users_page_%d", page-1)})
		}
		nav = append(nav, models.InlineKeyboardButton{Text: fmt.Sprintf("%d/%d", page, pages), CallbackData: "noop"})
		if page < pages {
			nav = append(nav, models.InlineKeyboardButton{Text: "▶️", CallbackData: fmt.Sprintf("users_page_%d", page+1)})
		}
		rows = append(rows, nav)
	}

	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "➕ Add User", CallbackData: "user_add"},
		{Text: "🛡️ Add Admin", CallbackData: "admin_add"},
	})
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "menu_back"},
	})

	editOrSend(ctx, b, update, sb.String(), &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// handleUserInfo — view single user
func handleUserInfo(ctx context.Context, b *tgbot.Bot, update *models.Update, userID string) {
	answerCb(ctx, b, update)
	u, _ := db.GetUser(userID)
	if u == nil {
		editOrSend(ctx, b, update, "❌ User မတွေ့ပါ", BackInline("users_menu"))
		return
	}

	used, _ := db.CountByOwner(u.ID)
	quotaStr := "∞"
	if u.Role != "admin" && u.Role != "superadmin" && u.SessionQuota != -1 {
		quotaStr = strconv.Itoa(u.SessionQuota)
	}

	name := "—"
	if u.FirstName != "" || u.LastName != "" {
		name = strings.TrimSpace(u.FirstName + " " + u.LastName)
	}
	username := "—"
	if u.Username != "" {
		username = "@" + u.Username
	}

	addedStr := fmtDate(u.AddedAt)
	lastSeenStr := fmtDate(u.LastSeen)

	text := fmt.Sprintf(
		"%s <b>%s</b>\n\n"+
			"🆔 <code>%s</code>\n"+
			"📛 %s\n"+
			"🎭 Role: <b>%s</b>\n"+
			"📊 Sessions: <b>%d</b> / %s\n"+
			"📅 Added: %s\n"+
			"🕐 Last seen: %s",
		roleEmoji(u.Role), name, u.ID, username, u.Role, used, quotaStr, addedStr, lastSeenStr,
	)

	var rows [][]models.InlineKeyboardButton
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "📱 View Sessions", CallbackData: "sess_owner_" + u.ID},
	})
	if u.Role == "user" {
		rows = append(rows, []models.InlineKeyboardButton{
			{Text: "✏️ Edit Quota", CallbackData: cbQuotaEditPrefix + u.ID},
		})
		rows = append(rows, []models.InlineKeyboardButton{
			{Text: "🛡️ → Admin", CallbackData: "promote_" + u.ID},
		})
	} else if u.Role == "admin" {
		rows = append(rows, []models.InlineKeyboardButton{
			{Text: "👤 → User", CallbackData: "demote_" + u.ID},
		})
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🗑️ Remove", CallbackData: "user_del_" + u.ID},
	})
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "users_menu"},
	})

	editOrSend(ctx, b, update, text, &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

// handleUserAdd / handleAdminAdd — prompt for user ID
func handleUserAdd(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleAddPrompt(ctx, b, update, "user")
}

func handleAdminAdd(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	handleAddPrompt(ctx, b, update, "admin")
}

func handleAddPrompt(ctx context.Context, b *tgbot.Bot, update *models.Update, mode string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	userID := strconv.FormatInt(from.ID, 10)
	SetState(userID, &State{Action: "await_user_target", AddMode: mode})

	title := "➕ <b>ADD USER</b>"
	if mode == "admin" {
		title = "🛡️ <b>ADD ADMIN</b>"
	}

	text := title + "\n\n📝 အောက်ပါတစ်မျိုးမျိုး ပို့ပါ:\n\n" +
		"1️⃣ User ID\n<code>123456789</code>\n\n" +
		"2️⃣ Username\n<code>@kyawpaing</code>\n\n" +
		"3️⃣ Forward message\n\n" +
		"❌ /cancel"

	editOrSend(ctx, b, update, text, BackCancelInline("users_menu"))
}

// handleUserTargetInput — parse user ID or @username
func handleUserTargetInput(ctx context.Context, b *tgbot.Bot, update *models.Update, state *State) bool {
	if update.Message == nil || update.Message.Text == "" {
		return false
	}
	userID := strconv.FormatInt(update.Message.From.ID, 10)
	chatID := update.Message.Chat.ID
	text := strings.TrimSpace(update.Message.Text)

	// Get target ID
	var targetID string
	var targetUser *models.User

	// Method 1: Forward message
	if update.Message.ForwardOrigin != nil {
		// Forward from user
		// (go-telegram/bot models - not easy to extract, fallback to text)
	}

	// Method 2: Pure numeric ID
	if isNumeric(text) {
		targetID = text
	}

	// Method 3: @username
	if strings.HasPrefix(text, "@") {
		// Get chat info from Telegram
		chat, err := b.GetChat(ctx, &tgbot.GetChatParams{ChatID: text})
		if err != nil {
			sendText(ctx, b, chatID, fmt.Sprintf("❌ Username resolve မရ: %s", errShort(err)), nil)
			return true
		}
		// ✅ Only allow private user chats (not channels/groups)
		if chat.Type != "private" {
			sendText(ctx, b, chatID, fmt.Sprintf(
				"❌ <b>%s</b> က <b>%s</b> ဖြစ်နေတယ် — User account ကိုပဲ ထည့်နိုင်တယ်", text, chat.Type,
			), nil)
			return true
		}
		targetID = strconv.FormatInt(chat.ID, 10)
		targetUser = &models.User{
			ID:        chat.ID,
			Username:  chat.Username,
			FirstName: chat.FirstName,
			LastName:  chat.LastName,
		}
	}

	if targetID == "" {
		sendText(ctx, b, chatID, "❌ ID / @username ပို့ပါ", nil)
		return true
	}

	// Check existing
	if existing, _ := db.GetUser(targetID); existing != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("⏭️ <code>%s</code> ရှိပြီးသား (role: %s)", targetID, existing.Role), nil)
		return true
	}

	// Insert user
	role := "user"
	quota := 20
	if state.AddMode == "admin" {
		role = "admin"
		quota = -1
	}

	username, firstName, lastName := "", "", ""
	if targetUser != nil {
		username = targetUser.Username
		firstName = targetUser.FirstName
		lastName = targetUser.LastName
	}

	if err := db.InsertUser(targetID, username, firstName, lastName, role, quota, userID); err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ %s", err.Error()), nil)
		return true
	}

	_ = db.Audit("user_add", userID, map[string]any{"target": targetID, "role": role})
	ClearState(userID)

	displayName := "ID:" + targetID
	if username != "" {
		displayName = "@" + username
	} else if firstName != "" {
		displayName = firstName
	}
	sendText(ctx, b, chatID,
		fmt.Sprintf("✅ <b>%s</b> → %s ထည့်ပြီး\n🆔 <code>%s</code>", displayName, role, targetID),
		BackInline("users_menu"))
	return true
}

// handleUserDeleteConfirm — confirm delete
func handleUserDeleteConfirm(ctx context.Context, b *tgbot.Bot, update *models.Update, targetID string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	// Can't delete self
	if strconv.FormatInt(from.ID, 10) == targetID {
		answerCbWithText(ctx, b, update, "❌ ကိုယ့်ကိုယ် မဖျက်နိုင်ပါ")
		return
	}

	u, _ := db.GetUser(targetID)
	if u == nil {
		editOrSend(ctx, b, update, "❌ User မတွေ့ပါ", BackInline("users_menu"))
		return
	}

	name := "ID:" + targetID
	if u.Username != "" {
		name = "@" + u.Username
	}

	text := fmt.Sprintf("⚠️ <b>%s</b> ကို ဖျက်မည်\n\nသေချာပါသလား?", name)
	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "✅ ဖျက်", CallbackData: "user_del_do_" + targetID},
				{Text: "❌ ပယ်", CallbackData: cbUserInfoPrefix + targetID},
			},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// handleUserDeleteDo — actually delete
func handleUserDeleteDo(ctx context.Context, b *tgbot.Bot, update *models.Update, targetID string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}
	if strconv.FormatInt(from.ID, 10) == targetID {
		answerCbWithText(ctx, b, update, "❌ ကိုယ့်ကိုယ်")
		return
	}

	u, _ := db.GetUser(targetID)
	if u == nil {
		editOrSend(ctx, b, update, "❌ User မတွေ့ပါ", BackInline("users_menu"))
		return
	}

	if err := db.DeleteUser(targetID); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ %s", err.Error()), BackInline("users_menu"))
		return
	}
	_ = db.Audit("user_del", strconv.FormatInt(from.ID, 10), map[string]any{"target": targetID, "role": u.Role})

	editOrSend(ctx, b, update, fmt.Sprintf("✅ <code>%s</code> ဖျက်ပြီး", targetID), BackInline("users_menu"))
}

// handlePromote — user → admin
func handlePromote(ctx context.Context, b *tgbot.Bot, update *models.Update, targetID string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	if err := db.UpdateUserRole(targetID, "admin"); err != nil {
		return
	}
	logErr(db.UpdateUserQuota(targetID, -1), "UpdateUserQuota")
	_ = db.Audit("promote_admin", strconv.FormatInt(from.ID, 10), map[string]any{"target": targetID})

	handleUserInfo(ctx, b, update, targetID)
}

// handleDemote — admin → user
func handleDemote(ctx context.Context, b *tgbot.Bot, update *models.Update, targetID string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	// Can't demote last admin
	admins, _ := db.ListAdmins()
	if len(admins) <= 1 {
		answerCbWithText(ctx, b, update, "❌ နောက်ဆုံး admin ကို demote မလုပ်နိုင်ပါ")
		return
	}

	if err := db.UpdateUserRole(targetID, "user"); err != nil {
		return
	}
	logErr(db.UpdateUserQuota(targetID, 20), "UpdateUserQuota")
	_ = db.Audit("demote_user", strconv.FormatInt(from.ID, 10), map[string]any{"target": targetID})

	handleUserInfo(ctx, b, update, targetID)
}

// ═══════════════════════════════════════════════════════════
// Helpers
// ═══════════════════════════════════════════════════════════

func roleEmoji(role string) string {
	switch role {
	case "superadmin":
		return "👑"
	case "admin":
		return "🛡️"
	default:
		return "👤"
	}
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
