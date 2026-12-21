package bot

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/telegram"
)

// handleDataMenu — data sub-menu
func handleDataMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	accs, _ := db.CountAccounts()
	text := fmt.Sprintf(
		"💾 <b>DATA</b>\n\n"+
			"👤 Sessions: <b>%d</b>\n\n"+
			"Backup / Export / Import လုပ်နိုင်သည်",
		accs,
	)

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "💾 Backup (JSON)", CallbackData: "backup_download"}, {Text: "📥 Export (CSV)", CallbackData: "export_csv"}},
			{{Text: "📤 Import (JSON)", CallbackData: "backup_import"}},
			{{Text: "📁 Accounts", CallbackData: "accounts_manage"}},
			{{Text: "🔙 Back", CallbackData: "menu_back"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// ═══════════════════════════════════════════════════════════
// Backup (JSON download)
// ═══════════════════════════════════════════════════════════

type backupAccount struct {
	Phone            string `json:"phone"`
	SessionEncrypted string `json:"session_encrypted,omitempty"`
	SessionData      string `json:"session_data,omitempty"` // base64 of actual session file
	Proxy            string `json:"proxy,omitempty"`
	OwnerID          string `json:"owner_id,omitempty"`
	DeviceModel      string `json:"device_model,omitempty"`
	DeviceSystem     string `json:"device_system,omitempty"`
	DeviceAppVersion string `json:"device_app_version,omitempty"`
	DeviceLang       string `json:"device_lang,omitempty"`
	DeviceAssignedAt int64  `json:"device_assigned_at,omitempty"`
	WarmupStartedAt  int64  `json:"warmup_started_at,omitempty"`
	CreatedAt        int64  `json:"created_at,omitempty"`
	UserAgent        string `json:"user_agent,omitempty"`
}

func handleBackupDownload(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	accs, _ := db.ListAccounts()
	if len(accs) == 0 {
		editOrSend(ctx, b, update, "❌ Account မရှိပါ", BackInline("menu_data"))
		return
	}

	// Build backup array
	backup := make([]backupAccount, 0, len(accs))
	for _, a := range accs {
		// ✅ Read session file (base64) so full restore works
		sessionData := ""
		if data, err := os.ReadFile(telegram.SessionPath(a.Phone)); err == nil {
			sessionData = base64.StdEncoding.EncodeToString(data)
		}
		backup = append(backup, backupAccount{
			Phone:            a.Phone,
			SessionEncrypted: a.SessionEncrypted,
			SessionData:      sessionData,
			Proxy:            a.Proxy,
			OwnerID:          a.OwnerID,
			DeviceModel:      a.DeviceModel,
			DeviceSystem:     a.DeviceSystem,
			DeviceAppVersion: a.DeviceAppVersion,
			DeviceLang:       a.DeviceLang,
			DeviceAssignedAt: a.DeviceAssignedAt,
			WarmupStartedAt:  a.WarmupStartedAt,
			CreatedAt:        a.CreatedAt,
			UserAgent:        a.UserAgent,
		})
	}

	data, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ %s", err.Error()), BackInline("menu_data"))
		return
	}

	filename := fmt.Sprintf("sessions-backup-%s.json", time.Now().Format("20060102-150405"))

	// Send as document
	var chatID int64
	if msg := cbMsg(update); msg != nil {
		chatID = msg.Chat.ID
	} else if update.Message != nil {
		chatID = update.Message.Chat.ID
	}
	if chatID == 0 {
		return
	}

	_, err = b.SendDocument(ctx, &tgbot.SendDocumentParams{
		ChatID: chatID,
		Document: &models.InputFileUpload{
			Filename: filename,
			Data:     bytes.NewReader(data),
		},
		Caption: fmt.Sprintf("💾 <b>BACKUP</b>\n\n📊 Accounts: <b>%d</b>\n📁 File: <code>%s</code>",
			len(accs), filename),
		ParseMode: models.ParseModeHTML,
	})
	if err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Send error: %s", err.Error()), BackInline("menu_data"))
		return
	}

	_ = db.Audit("session_backup_download", strconv.FormatInt(from.ID, 10), map[string]any{"count": len(accs)})
}

// ═══════════════════════════════════════════════════════════
// Export (CSV)
// ═══════════════════════════════════════════════════════════

func handleExportCSV(ctx context.Context, b *tgbot.Bot, update *models.Update) {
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
		editOrSend(ctx, b, update, "❌ Account မရှိပါ", BackInline("menu_data"))
		return
	}

	// Build CSV
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"phone", "proxy", "owner_id", "status", "device_model", "device_system", "created_at", "last_error"})
	for _, a := range accs {
		created := ""
		if a.CreatedAt > 0 {
			created = time.UnixMilli(a.CreatedAt).Format(time.RFC3339)
		}
		_ = w.Write([]string{
			a.Phone,
			strings.ReplaceAll(a.Proxy, ",", ";"),
			a.OwnerID,
			a.Status,
			a.DeviceModel,
			a.DeviceSystem,
			created,
			strings.ReplaceAll(a.LastError, ",", ";"),
		})
	}
	w.Flush()

	filename := fmt.Sprintf("sessions-%s.csv", time.Now().Format("20060102-150405"))

	var chatID int64
	if msg := cbMsg(update); msg != nil {
		chatID = msg.Chat.ID
	}
	if chatID == 0 {
		return
	}

	_, err := b.SendDocument(ctx, &tgbot.SendDocumentParams{
		ChatID: chatID,
		Document: &models.InputFileUpload{
			Filename: filename,
			Data:     bytes.NewReader(buf.Bytes()),
		},
		Caption:   fmt.Sprintf("📥 <b>EXPORT CSV</b>\n\n📊 Sessions: <b>%d</b>", len(accs)),
		ParseMode: models.ParseModeHTML,
	})
	if err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ Send error: %s", err.Error()), BackInline("menu_data"))
		return
	}

	_ = db.Audit("export_csv", strconv.FormatInt(from.ID, 10), map[string]any{"count": len(accs)})
}

// ═══════════════════════════════════════════════════════════
// Import (JSON upload)
// ═══════════════════════════════════════════════════════════

func handleBackupImportPrompt(ctx context.Context, b *tgbot.Bot, update *models.Update) {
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

	SetState(userID, &State{Action: "import_sessions"})

	text := "📥 <b>IMPORT (JSON)</b>\n\n" +
		"Backup ယူထားတဲ့ <code>.json</code> ဖိုင်ကို ဒီ Chat ထဲ တင်ပါ။\n\n" +
		"⚠️ Existing accounts ကို <b>update</b> လုပ်မယ် (delete မလုပ်ဘူး)\n" +
		"🆕 အသစ်ဆိုရင် <b>insert</b> လုပ်မယ်\n\n" +
		"❌ /cancel"

	editOrSend(ctx, b, update, text, BackCancelInline("menu_data"))
}

func handleImportDocument(ctx context.Context, b *tgbot.Bot, update *models.Update, state *State) bool {
	if update.Message == nil || update.Message.Document == nil {
		return false
	}
	doc := update.Message.Document
	chatID := update.Message.Chat.ID
	userID := strconv.FormatInt(update.Message.From.ID, 10)

	filename := doc.FileName
	ext := ""
	if i := strings.LastIndex(filename, "."); i >= 0 {
		ext = strings.ToLower(filename[i:])
	}
	if ext != ".json" {
		sendText(ctx, b, chatID, "❌ <code>.json</code> ဖိုင်ပဲ လက်ခံပါတယ်", nil)
		return true
	}
	if doc.FileSize > 20*1024*1024 {
		sendText(ctx, b, chatID, fmt.Sprintf("❌ File ကြီးလွန်း — %.1fMB (max 20MB)", float64(doc.FileSize)/1024/1024), nil)
		return true
	}

	sendText(ctx, b, chatID, fmt.Sprintf("📥 <b>%s</b> ဖတ်နေသည်...", filename), nil)

	// Download file
	file, err := b.GetFile(ctx, &tgbot.GetFileParams{FileID: doc.FileID})
	if err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ get file: %s", errShort(err)), nil)
		return true
	}

	cfg := config.Get()
	url := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", cfg.Bot.Token, file.FilePath)

	httpCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(httpCtx, "GET", url, nil)
	if err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ request: %s", errShort(err)), nil)
		return true
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ download: %s", errShort(err)), nil)
		return true
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 20*1024*1024))
	if err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ read: %s", errShort(err)), nil)
		return true
	}

	// Parse JSON
	var backup []backupAccount
	if err := json.Unmarshal(data, &backup); err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ JSON parse: %s", errShort(err)), nil)
		return true
	}

	if len(backup) == 0 {
		ClearState(userID)
		sendText(ctx, b, chatID, "❌ File ထဲမှာ account မရှိပါ", nil)
		return true
	}

	added, updated := 0, 0
	for _, acc := range backup {
		if acc.Phone == "" {
			continue
		}
		// ✅ Skip only if BOTH session fields empty
		if acc.SessionEncrypted == "" && acc.SessionData == "" {
			continue
		}

		// ✅ Restore session file from base64 (full restore)
		if acc.SessionData != "" {
			if data, err := base64.StdEncoding.DecodeString(acc.SessionData); err == nil {
				sessionPath := telegram.SessionPath(acc.Phone)
				_ = os.MkdirAll(filepath.Dir(sessionPath), 0o755)
				_ = os.WriteFile(sessionPath, data, 0o600)
			}
		}

		if existing, _ := db.GetAccount(acc.Phone); existing != nil {
			// Update session + proxy only (don't overwrite owner etc)
			logErr(db.UpdateAccountSession(acc.Phone, acc.SessionEncrypted), "UpdateAccountSession")
			if acc.Proxy != "" {
				logErr(db.UpdateAccountProxy(acc.Phone, acc.Proxy), "UpdateAccountProxy")
			}
			logErr(db.MarkActive(acc.Phone), "MarkActive")
			updated++
		} else {
			// Insert new
			dba := &db.Account{
				Phone:            acc.Phone,
				SessionEncrypted: acc.SessionEncrypted,
				Proxy:            acc.Proxy,
				OwnerID:          acc.OwnerID,
				DeviceModel:      acc.DeviceModel,
				DeviceSystem:     acc.DeviceSystem,
				DeviceAppVersion: acc.DeviceAppVersion,
				DeviceLang:       acc.DeviceLang,
				UserAgent:        acc.UserAgent,
				WarmupStartedAt:  acc.WarmupStartedAt,
				CreatedAt:        acc.CreatedAt,
			}
			if err := db.InsertAccount(dba); err == nil {
				added++
			}
		}
	}

	_ = db.Audit("session_import", userID, map[string]any{
		"added": added, "updated": updated, "total": len(backup),
	})
	ClearState(userID)

	text := fmt.Sprintf(
		"✅ <b>Import ပြီးပါပြီ</b>\n\n"+
			"➕ အသစ်ထည့်: <b>%d</b>\n"+
			"🔄 Update: <b>%d</b>\n"+
			"📊 File total: <b>%d</b>",
		added, updated, len(backup),
	)
	sendText(ctx, b, chatID, text, BackInline("menu_data"))
	return true
}

// ═══════════════════════════════════════════════════════════
// Accounts Management
// ═══════════════════════════════════════════════════════════

const accountPageSize = 15

func handleAccountsManage(ctx context.Context, b *tgbot.Bot, update *models.Update, page int) {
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
	if len(accs) == 0 {
		editOrSend(ctx, b, update, "📁 <b>ACCOUNTS</b>\n\nAccount မရှိပါ", BackInline("menu_data"))
		return
	}

	total := len(accs)
	pages := (total + accountPageSize - 1) / accountPageSize
	if page < 1 {
		page = 1
	}
	if page > pages {
		page = pages
	}
	start := (page - 1) * accountPageSize
	end := start + accountPageSize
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
	sb.WriteString(fmt.Sprintf("📁 <b>ACCOUNTS (%d)</b>  Page %d/%d\n\n", total, page, pages))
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
		sb.WriteString(fmt.Sprintf("%d. %s<code>%s</code> %s → %s\n",
			n, deadIcon, maskPhone(a.Phone), proxyIcon, ownerName(a.OwnerID)))
	}

	// Buttons
	var rows [][]models.InlineKeyboardButton
	var row []models.InlineKeyboardButton
	for _, a := range slice {
		short := maskPhone(a.Phone)
		row = append(row, models.InlineKeyboardButton{
			Text:         short,
			CallbackData: cbAccViewPrefix + a.Phone,
		})
		if len(row) == 3 {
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
			nav = append(nav, models.InlineKeyboardButton{Text: "◀️", CallbackData: fmt.Sprintf("acc_p_%d", page-1)})
		}
		nav = append(nav, models.InlineKeyboardButton{Text: fmt.Sprintf("%d/%d", page, pages), CallbackData: "noop"})
		if page < pages {
			nav = append(nav, models.InlineKeyboardButton{Text: "▶️", CallbackData: fmt.Sprintf("acc_p_%d", page+1)})
		}
		rows = append(rows, nav)
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: "menu_data"},
	})

	editOrSend(ctx, b, update, sb.String(), &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

func handleAccountView(ctx context.Context, b *tgbot.Bot, update *models.Update, phone string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	acc, _ := db.GetAccount(phone)
	if acc == nil {
		editOrSend(ctx, b, update, "❌ Account မတွေ့ပါ", BackInline("accounts_manage"))
		return
	}

	statusStr := "✅ Active"
	if acc.Status == "dead" {
		statusStr = "⚠️ Dead"
	}
	proxyStr := "none"
	if acc.Proxy != "" {
		proxyStr = acc.Proxy
	}

	lastRun := "—"
	if acc.LastRunAt > 0 {
		lastRun = fmtDate(acc.LastRunAt)
	}
	lastSuccess := "—"
	if acc.LastSuccessAt > 0 {
		lastSuccess = fmtDate(acc.LastSuccessAt)
	}

	text := fmt.Sprintf(
		"👤 <b>ACCOUNT</b>\n\n"+
			"📞 <code>%s</code>\n"+
			"🌐 <code>%s</code>\n"+
			"📡 %s\n"+
			"👤 Owner: %s\n"+
			"📱 %s (%s)\n"+
			"📅 Created: %s\n"+
			"🕐 Last run: %s\n"+
			"✅ Last success: %s\n"+
			"❤️ Health: %d/100\n"+
			"⚠️ Fails: %d",
		acc.Phone, truncateProxy(proxyStr, 40), statusStr,
		ownerName(acc.OwnerID),
		acc.DeviceModel, acc.DeviceSystem,
		fmtDate(acc.CreatedAt), lastRun, lastSuccess,
		acc.HealthScore, acc.ConsecutiveFails,
	)
	if acc.LastError != "" {
		text += fmt.Sprintf("\n\n⚠️ Last error: <code>%s</code>", truncateProxy(acc.LastError, 60))
	}

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "🗑️ Delete", CallbackData: "acc_del_confirm_" + acc.Phone},
				{Text: "🔄 Transfer", CallbackData: "acc_transfer_" + acc.Phone},
			},
			{{Text: "🔙 Back", CallbackData: "accounts_manage"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

func handleAccountDeleteConfirm(ctx context.Context, b *tgbot.Bot, update *models.Update, phone string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	text := fmt.Sprintf("⚠️ <b>%s</b> ကို ဖျက်မည်\n\nSession file ပါ ဖျက်မယ်\n\nသေချာပါသလား?",
		maskPhone(phone))

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: "✅ ဖျက်", CallbackData: "acc_del_do_" + phone},
				{Text: "❌ ပယ်", CallbackData: "accounts_manage"},
			},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

func handleAccountDeleteDo(ctx context.Context, b *tgbot.Bot, update *models.Update, phone string) {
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

	acc, _ := db.GetAccount(phone)
	if acc == nil {
		editOrSend(ctx, b, update, "❌ Not found", BackInline("accounts_manage"))
		return
	}

	// Backup before delete
	backupDir := config.BackupDir()
	_ = os.MkdirAll(backupDir, 0o755)
	backupFile := filepath.Join(backupDir,
		fmt.Sprintf("acc-delete-%s-%s.json", phone, time.Now().Format("20060102-150405")))

	single := []backupAccount{{
		Phone:            acc.Phone,
		SessionEncrypted: acc.SessionEncrypted,
		Proxy:            acc.Proxy,
		OwnerID:          acc.OwnerID,
		DeviceModel:      acc.DeviceModel,
		DeviceSystem:     acc.DeviceSystem,
		DeviceAppVersion: acc.DeviceAppVersion,
		DeviceLang:       acc.DeviceLang,
		UserAgent:        acc.UserAgent,
	}}
	if data, err := json.MarshalIndent(single, "", "  "); err == nil {
		_ = os.WriteFile(backupFile, data, 0o644)
	}

	logErr(db.DeleteAccount(phone), "DeleteAccount")
	_ = os.Remove(telegram.SessionPath(phone))
	_ = db.Audit("account_del", userID, map[string]any{"phone": phone, "backup": filepath.Base(backupFile)})

	text := fmt.Sprintf(
		"✅ <b>%s</b> ဖျက်ပြီး\n\n"+
			"💾 Backup: <code>%s</code>",
		maskPhone(phone), filepath.Base(backupFile),
	)
	editOrSend(ctx, b, update, text, BackInline("accounts_manage"))
}

func handleAccountTransferPrompt(ctx context.Context, b *tgbot.Bot, update *models.Update, phone string) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	users, _ := db.ListUsers()
	var rows [][]models.InlineKeyboardButton
	count := 0
	for _, u := range users {
		name := userDisplayName(u)
		short := name
		if len(short) > 20 {
			short = short[:18] + "…"
		}
		rows = append(rows, []models.InlineKeyboardButton{
			{Text: roleEmoji(u.Role) + " " + short, CallbackData: "acc_transfer_do_" + phone + "_" + u.ID},
		})
		count++
		if count >= 10 {
			break
		}
	}
	rows = append(rows, []models.InlineKeyboardButton{
		{Text: "🔙 Back", CallbackData: cbAccViewPrefix + phone},
	})

	text := fmt.Sprintf("🔄 <b>%s</b> → ဘယ် user?", maskPhone(phone))
	editOrSend(ctx, b, update, text, &models.InlineKeyboardMarkup{InlineKeyboard: rows})
}

func handleAccountTransferDo(ctx context.Context, b *tgbot.Bot, update *models.Update, phone, toUserID string) {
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

	acc, _ := db.GetAccount(phone)
	if acc == nil {
		editOrSend(ctx, b, update, "❌ Account မတွေ့ပါ", BackInline("accounts_manage"))
		return
	}

	if err := db.DB.QueryRow(`SELECT 1`).Scan(new(int)); err != nil {
		// noop guard
	}
	_, err := db.DB.Exec(`UPDATE accounts SET owner_id = ? WHERE phone = ?`, toUserID, phone)
	if err != nil {
		editOrSend(ctx, b, update, fmt.Sprintf("❌ %s", err.Error()), BackInline("accounts_manage"))
		return
	}

	_ = db.Audit("account_transfer", userID, map[string]any{"phone": phone, "to": toUserID})

	text := fmt.Sprintf("✅ <b>%s</b> → <code>%s</code>", maskPhone(phone), toUserID)
	editOrSend(ctx, b, update, text, BackInline("accounts_manage"))
}
