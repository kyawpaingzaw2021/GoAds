package bot

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/device"
	"github.com/kyawpaingzaw2021/GoAds/internal/telegram"
)

const sessionPageSize = 15

var authErrorKeywords = []string{
	"AUTH_KEY_UNREGISTERED",
	"SESSION_REVOKED",
	"USER_DEACTIVATED",
	"AUTH_KEY_DUPLICATED",
}

// handleSessionsMenu — main sessions menu
func handleSessionsMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	accs, _ := db.ListAccounts()
	active, dead := 0, 0
	for _, a := range accs {
		if a.Status == "dead" {
			dead++
		} else {
			active++
		}
	}

	text := fmt.Sprintf(
		"📱 <b>SESSIONS</b>\n\n"+
			"📊 Total: <b>%d</b>\n"+
			"✅ Active: <b>%d</b>\n"+
			"❌ Dead: <b>%d</b>",
		len(accs), active, dead,
	)

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "📱 All Sessions", CallbackData: "sessions_all"}, {Text: "🔐 Add Session", CallbackData: "session_add"}},
			{{Text: "🔍 Dead Check", CallbackData: "dead_session_check"}},
			{{Text: "🧹 Clean Dead", CallbackData: "sess_clean_check"}},
			{{Text: "🔙 Back", CallbackData: "menu_back"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// handleSessionsAll — paginated list of all sessions
func handleSessionsAll(ctx context.Context, b *tgbot.Bot, update *models.Update, page int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	accs, _ := db.ListAccountsLite()
	if len(accs) == 0 {
		editOrSend(ctx, b, update, "📱 <b>ALL SESSIONS</b>\n\nSession မရှိပါ", BackInline("menu_sessions"))
		return
	}

	total := len(accs)
	pages := (total + sessionPageSize - 1) / sessionPageSize
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * sessionPageSize
	end := start + sessionPageSize
	if end > total {
		end = total
	}
	slice := accs[start:end]

	active, dead := 0, 0
	for _, a := range accs {
		if a.Status == "dead" {
			dead++
		} else {
			active++
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📱 <b>ALL SESSIONS (%d)</b>  Page %d/%d\n\n", total, page, pages))
	sb.WriteString(fmt.Sprintf("✅ Active: %d  ❌ Dead: %d\n\n", active, dead))

	for i, a := range slice {
		n := start + i + 1
		deadIcon := ""
		if a.Status == "dead" {
			deadIcon = "⚠️ "
		}
		proxyIcon := "❌"
		if a.Proxy != "" {
			proxyIcon = "🌐"
		}
		owner := ownerName(a.OwnerID)
		sb.WriteString(fmt.Sprintf("%d. %s<code>%s</code> %s → %s\n",
			n, deadIcon, maskPhone(a.Phone), proxyIcon, owner))
	}

	kb := buildSessionListKeyboard(slice, page, pages, "sessions_all_p")
	editOrSend(ctx, b, update, sb.String(), kb)
}

// handleSessionsMine — user's own sessions
func handleSessionsMine(ctx context.Context, b *tgbot.Bot, update *models.Update, page int) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)

	accs, _ := db.AccountsByOwner(userID)
	if len(accs) == 0 {
		kb := &models.InlineKeyboardMarkup{
			InlineKeyboard: [][]models.InlineKeyboardButton{
				{{Text: "🔐 Create Session", CallbackData: "session_add"}},
				{{Text: "🔙 Back", CallbackData: "menu_back"}},
			},
		}
		editOrSend(ctx, b, update, "📱 <b>MY SESSIONS</b>\n\nSession မရှိပါ", kb)
		return
	}

	total := len(accs)
	pages := (total + sessionPageSize - 1) / sessionPageSize
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * sessionPageSize
	end := start + sessionPageSize
	if end > total {
		end = total
	}
	slice := accs[start:end]

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📱 <b>MY SESSIONS (%d)</b>  Page %d/%d\n\n", total, page, pages))
	for i, a := range slice {
		n := start + i + 1
		deadIcon := ""
		if a.Status == "dead" {
			deadIcon = "⚠️ "
		}
		proxyIcon := "❌"
		if a.Proxy != "" {
			proxyIcon = "🌐"
		}
		sb.WriteString(fmt.Sprintf("%d. %s<code>%s</code> %s\n",
			n, deadIcon, maskPhone(a.Phone), proxyIcon))
		if a.DeviceModel != "" {
			sb.WriteString(fmt.Sprintf("   📱 %s\n", a.DeviceModel))
		}
	}

	kb := buildSessionListKeyboard(slice, page, pages, "sessions_my_p")
	editOrSend(ctx, b, update, sb.String(), kb)
}

// handleDeadSessionCheck — trigger live dead check (via watcher job)
func handleDeadSessionCheck(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		answerCbWithText(ctx, b, update, "⛔ Super Admin သာ")
		return
	}

	accs, _ := db.ListAccounts()
	if len(accs) == 0 {
		editOrSend(ctx, b, update, "❌ Account မရှိပါ", BackInline("menu_sessions"))
		return
	}

	editOrSend(ctx, b, update, fmt.Sprintf(
		"🔍 <b>Dead check</b>\n\n⚠️ Checking %d accounts (concurrent, 15 workers)...", len(accs),
	), BackInline("menu_sessions"))

	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
		defer cancel()

		type result struct {
			phone  string
			status string // "alive" | "dead"
		}

		results := make(chan result, len(accs))
		sem := make(chan struct{}, 15)
		var wg sync.WaitGroup

		for _, acc := range accs {
			wg.Add(1)
			go func(a *db.Account) {
				defer wg.Done()
				defer func() {
					if r := recover(); r != nil {
						results <- result{phone: a.Phone, status: "dead"}
					}
				}()

				sem <- struct{}{}
				defer func() { <-sem }()

				// No session file → dead
				if !telegram.SessionExists(a.Phone) {
					results <- result{phone: a.Phone, status: "dead"}
					return
				}

				dev := device.Device{
					Model:  a.DeviceModel,
					System: a.DeviceSystem,
					App:    a.DeviceAppVersion,
					Lang:   a.DeviceLang,
				}

				authorized, _, err := telegram.IsAuthorized(bgCtx, a.Phone, dev, a.Proxy)
				if err != nil {
					if isAuthError(err.Error()) {
						results <- result{phone: a.Phone, status: "dead"}
					} else {
						// Network error → treat as alive (don't mark dead)
						results <- result{phone: a.Phone, status: "alive"}
					}
					return
				}
				if !authorized {
					results <- result{phone: a.Phone, status: "dead"}
				} else {
					results <- result{phone: a.Phone, status: "alive"}
				}
			}(acc)
		}

		go func() {
			wg.Wait()
			close(results)
		}()

		alive, dead, marked := 0, 0, 0
		for r := range results {
			if r.status == "alive" {
				alive++
				logErr(db.MarkActive(r.phone), "MarkActive")
			} else {
				dead++
				logErr(db.MarkDead(r.phone), "MarkDead")
				marked++
			}
		}

		_ = db.Audit("dead_session_check", "system", map[string]any{
			"total": len(accs), "alive": alive, "dead": dead, "marked": marked,
		})

		text := fmt.Sprintf(
			"🔍 <b>DEAD CHECK DONE</b>\n\n"+
				"📊 Total: <b>%d</b>\n"+
				"✅ Alive: <b>%d</b>\n"+
				"❌ Dead: <b>%d</b>\n"+
				"🚫 Marked dead: <b>%d</b>",
			len(accs), alive, dead, marked,
		)
		for _, id := range config.Get().Bot.SuperAdminIDs {
			_, _ = b.SendMessage(bgCtx, &tgbot.SendMessageParams{
				ChatID:    id,
				Text:      text,
				ParseMode: models.ParseModeHTML,
			})
		}
	}()
}

func handleSessCleanCheck(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	accs, _ := db.ListAccountsLite()
	var dead []*db.Account
	for _, a := range accs {
		if a.Status == "dead" || isAuthError(a.LastError) {
			dead = append(dead, a)
		}
	}

	if len(dead) == 0 {
		editOrSend(ctx, b, update, "✅ Dead session မရှိ", BackInline("menu_sessions"))
		return
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🧹 <b>DEAD SESSIONS</b>\n\n❌ %d ခု\n\n", len(dead)))
	for i, d := range dead {
		if i >= 15 {
			sb.WriteString(fmt.Sprintf("... +%d more\n", len(dead)-15))
			break
		}
		sb.WriteString(fmt.Sprintf("%d. <code>%s</code>\n", i+1, maskPhone(d.Phone)))
	}
	sb.WriteString("\nဖျက်မလား? (backup ကို auto-create လုပ်မယ်)")

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: fmt.Sprintf("✅ %d ဖျက်", len(dead)), CallbackData: "sess_clean_do"}},
			{{Text: "❌ ပယ်", CallbackData: "menu_sessions"}},
		},
	}
	editOrSend(ctx, b, update, sb.String(), kb)
}

// handleSessCleanDo — delete dead sessions with backup
func handleSessCleanDo(ctx context.Context, b *tgbot.Bot, update *models.Update) {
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

	accs, _ := db.ListAccountsLite()
	var dead []*db.Account
	for _, a := range accs {
		if a.Status == "dead" || isAuthError(a.LastError) {
			dead = append(dead, a)
		}
	}
	if len(dead) == 0 {
		editOrSend(ctx, b, update, "❌ Dead list empty", BackInline("menu_sessions"))
		return
	}

	// Backup
	backupDir := config.BackupDir()
	_ = os.MkdirAll(backupDir, 0o755)
	backupFile := filepath.Join(backupDir,
		fmt.Sprintf("dead-clean-%s.txt", time.Now().Format("20060102-150405")))

	var backupSb strings.Builder
	for _, d := range dead {
		backupSb.WriteString(fmt.Sprintf("%s|%s|%s|%s\n",
			d.Phone, d.OwnerID, d.Status, d.LastError))
	}
	_ = os.WriteFile(backupFile, []byte(backupSb.String()), 0o644)

	// Delete
	removed := 0
	for _, d := range dead {
		if err := db.DeleteAccount(d.Phone); err == nil {
			removed++
			// Also remove session file
			_ = os.Remove(telegram.SessionPath(d.Phone))
		}
	}

	_ = db.Audit("dead_cleanup", userID, map[string]any{
		"count":  removed,
		"backup": filepath.Base(backupFile),
	})

	remaining, _ := db.CountAccounts()
	text := fmt.Sprintf(
		"✅ <b>DEAD CLEANUP</b>\n\n"+
			"🗑️ Removed: <b>%d</b>\n"+
			"📁 Remaining: <b>%d</b>\n"+
			"💾 Backup: <code>%s</code>",
		removed, remaining, filepath.Base(backupFile),
	)
	editOrSend(ctx, b, update, text, BackInline("menu_sessions"))
}

// handleSessView — view single session details
func handleSessView(ctx context.Context, b *tgbot.Bot, update *models.Update, phone string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil {
		return
	}

	acc, _ := db.GetAccount(phone)
	if acc == nil {
		editOrSend(ctx, b, update, "❌ Session မတွေ့ပါ", BackInline("sessions_all"))
		return
	}

	// Check ownership
	if user.Role != "superadmin" && user.Role != "admin" && acc.OwnerID != strconv.FormatInt(from.ID, 10) {
		editOrSend(ctx, b, update, "⛔ ဒီ session က မင်းမဟုတ်ပါ", BackInline("menu_back"))
		return
	}

	statusIcon := "✅ Active"
	if acc.Status == "dead" {
		statusIcon = "⚠️ Dead"
	}

	proxyStr := acc.Proxy
	if proxyStr == "" {
		proxyStr = "none"
	}

	text := fmt.Sprintf(
		"👤 <b>SESSION</b>\n\n"+
			"📞 <code>%s</code>\n"+
			"🌐 <code>%s</code>\n"+
			"📡 %s\n"+
			"👤 Owner: %s\n"+
			"📱 %s (%s)\n"+
			"📅 Created: %s\n"+
			"❤️ Health: %d/100",
		acc.Phone,
		truncateProxy(proxyStr, 40),
		statusIcon,
		ownerName(acc.OwnerID),
		acc.DeviceModel, acc.DeviceSystem,
		fmtDate(acc.CreatedAt),
		acc.HealthScore,
	)

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "🗑️ Delete", CallbackData: cbSessDelConfirm + acc.Phone}},
			{{Text: "🔙 Back", CallbackData: "sessions_all"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// handleSessDeleteConfirm — confirm single delete
func handleSessDeleteConfirm(ctx context.Context, b *tgbot.Bot, update *models.Update, phone string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil {
		return
	}

	acc, _ := db.GetAccount(phone)
	if acc == nil {
		editOrSend(ctx, b, update, "❌ Not found", BackInline("sessions_all"))
		return
	}

	if user.Role != "superadmin" && user.Role != "admin" && acc.OwnerID != strconv.FormatInt(from.ID, 10) {
		return
	}

	text := fmt.Sprintf("⚠️ <b>%s</b> ကို ဖျက်မည်\n\nသေချာပါသလား?", maskPhone(phone))
	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "✅ ဖျက်", CallbackData: cbSessDelDo + phone}},
			{{Text: "❌ ပယ်", CallbackData: "sessions_all"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// handleSessDeleteDo — actually delete
func handleSessDeleteDo(ctx context.Context, b *tgbot.Bot, update *models.Update, phone string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)

	acc, _ := db.GetAccount(phone)
	if acc == nil {
		editOrSend(ctx, b, update, "❌ Not found", BackInline("sessions_all"))
		return
	}

	// ✅ Ownership check (admin/superadmin OR owner)
	user, _ := db.GetUser(userID)
	if user == nil {
		return
	}
	if user.Role != "superadmin" && user.Role != "admin" && acc.OwnerID != userID {
		editOrSend(ctx, b, update, "⛔ ဒီ session က မင်းမဟုတ်ပါ", BackInline("sessions_all"))
		return
	}

	if err := db.DeleteAccount(phone); err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ %s", err.Error()), BackInline("sessions_all"))
		return
	}
	_ = os.Remove(telegram.SessionPath(phone))
	_ = db.Audit("session_del", userID, map[string]any{"phone": phone})

	text := fmt.Sprintf("✅ <code>%s</code> ဖျက်ပြီး", maskPhone(phone))
	editOrSend(ctx, b, update, text, BackInline("sessions_all"))
}

// ═══════════════════════════════════════════════════════════
// Helpers
// ═══════════════════════════════════════════════════════════

func buildSessionListKeyboard(slice []*db.Account, page, pages int, pagePrefix string) *models.InlineKeyboardMarkup {
	var rows [][]models.InlineKeyboardButton

	// Row per session (3 per row)
	var row []models.InlineKeyboardButton
	for _, a := range slice {
		short := maskPhone(a.Phone)
		btn := models.InlineKeyboardButton{
			Text:         "📱 " + short,
			CallbackData: cbSessViewPrefix + a.Phone,
		}
		row = append(row, btn)
		if len(row) == 2 {
			rows = append(rows, row)
			row = nil
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}

	// Navigation
	if pages > 1 {
		var nav []models.InlineKeyboardButton
		if page > 1 {
			nav = append(nav, models.InlineKeyboardButton{
				Text: "◀️", CallbackData: fmt.Sprintf("%s_%d", pagePrefix, page-1),
			})
		}
		nav = append(nav, models.InlineKeyboardButton{
			Text: fmt.Sprintf("%d/%d", page, pages), CallbackData: "noop",
		})
		if page < pages {
			nav = append(nav, models.InlineKeyboardButton{
				Text: "▶️", CallbackData: fmt.Sprintf("%s_%d", pagePrefix, page+1),
			})
		}
		rows = append(rows, nav)
	}

	// Back
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "menu_sessions"},
	})

	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func maskPhone(phone string) string {
	if len(phone) <= 6 {
		return phone
	}
	return phone[:4] + "•••" + phone[len(phone)-3:]
}

func ownerName(ownerID string) string {
	if ownerID == "" {
		return "⚠️ no-owner"
	}
	u, _ := db.GetUser(ownerID)
	if u == nil {
		return "ID:" + ownerID
	}
	if u.Username != "" {
		return "@" + u.Username
	}
	if u.FirstName != "" {
		return u.FirstName
	}
	return "ID:" + ownerID
}

func fmtDate(ms int64) string {
	if ms == 0 {
		return "—"
	}
	t := time.UnixMilli(ms)
	return t.Format("2006-01-02 15:04")
}

func isAuthError(errMsg string) bool {
	if errMsg == "" {
		return false
	}
	upper := strings.ToUpper(errMsg)
	for _, kw := range authErrorKeywords {
		if strings.Contains(upper, kw) {
			return true
		}
	}
	return false
}
