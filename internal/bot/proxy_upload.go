package bot

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/proxy"
)

func handleProxyUpload(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	userID := strconv.FormatInt(from.ID, 10)
	user, _ := db.GetUser(userID)
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		if update.CallbackQuery != nil {
			answerCbWithText(ctx, b, update, "⛔ Admin သာ")
		}
		return
	}

	SetState(userID, &State{Action: "proxy_upload"})

	text := "📤 <b>PROXY UPLOAD</b>\n\n" +
		"📋 <b>Formats (auto-detect):</b>\n" +
		"• <code>socks5://user:pass@host:port</code>\n" +
		"• <code>host:port</code> → socks5:// auto\n" +
		"• <code>host,port,user,pass</code> (CSV)\n" +
		"• <code>host:port:user:pass</code> (colon)\n\n" +
		"📎 <b>Two methods:</b>\n" +
		"1️⃣ Paste text (multiple lines)\n" +
		"2️⃣ Upload <code>.txt</code> / <code>.csv</code> file\n\n" +
		"⚠️ HTTP/HTTPS proxies → rejected (Telegram needs SOCKS)\n\n" +
		"❌ /cancel"

	if update.CallbackQuery != nil {
		answerCb(ctx, b, update)
		editOrSend(ctx, b, update, text, BackCancelInline("menu_proxy"))
	} else if update.Message != nil {
		sendText(ctx, b, update.Message.Chat.ID, text, BackCancelInline("menu_proxy"))
	}
}

func handleProxyUploadInput(ctx context.Context, b *tgbot.Bot, update *models.Update, state *State) bool {
	if update.Message == nil || update.Message.Text == "" {
		return false
	}
	chatID := update.Message.Chat.ID
	userID := strconv.FormatInt(update.Message.From.ID, 10)

	result := proxy.AddBulk(config.ProxiesFile(), update.Message.Text)
	ClearState(userID)

	_ = db.Audit("proxy_upload", userID, map[string]any{
		"added":    result.Added,
		"rejected": result.Rejected,
		"total":    result.Total,
	})

	text := fmt.Sprintf(
		"✅ <b>Upload ပြီး</b>\n\n"+
			"➕ Added: <b>%d</b>\n"+
			"⚠️ Rejected: <b>%d</b>\n"+
			"📊 Pool total: <b>%d</b>",
		result.Added, result.Rejected, result.Total,
	)
	sendText(ctx, b, chatID, text, BackInline("proxy_menu"))
	return true
}

func handleProxyDocument(ctx context.Context, b *tgbot.Bot, update *models.Update, state *State) bool {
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
	if ext != ".txt" && ext != ".csv" {
		sendText(ctx, b, chatID, "❌ <code>.txt</code> / <code>.csv</code> ပဲ လက်ခံတယ်", nil)
		return true
	}
	if doc.FileSize > 10*1024*1024 {
		sendText(ctx, b, chatID, fmt.Sprintf("❌ File ကြီးလွန်း — %.1fMB (max 10MB)", float64(doc.FileSize)/1024/1024), nil)
		return true
	}

	sendText(ctx, b, chatID, fmt.Sprintf("📥 <b>%s</b> ဖတ်နေသည်...", filename), nil)

	file, err := b.GetFile(ctx, &tgbot.GetFileParams{FileID: doc.FileID})
	if err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ get file: %s", errShort(err)), nil)
		return true
	}

	// Build download URL: https://api.telegram.org/file/bot<token>/<file_path>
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
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
	if err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ read: %s", errShort(err)), nil)
		return true
	}

	content := string(data)

	// CSV cleanup
	if ext == ".csv" {
		lines := strings.Split(content, "\n")
		cleaned := make([]string, 0, len(lines))
		for _, line := range lines {
			first := strings.SplitN(line, ",", 2)[0]
			first = strings.TrimSpace(first)
			if first == "" {
				continue
			}
			lower := strings.ToLower(first)
			if lower == "proxy" || lower == "host" || lower == "socks" || lower == "socks5" || lower == "socks5h" {
				continue
			}
			cleaned = append(cleaned, first)
		}
		content = strings.Join(cleaned, "\n")
	}

	result := proxy.AddBulk(config.ProxiesFile(), content)
	ClearState(userID)

	_ = db.Audit("proxy_upload", userID, map[string]any{
		"file":     filename,
		"added":    result.Added,
		"rejected": result.Rejected,
		"total":    result.Total,
	})

	text := fmt.Sprintf(
		"✅ <b>Upload ပြီး</b>\n\n"+
			"📁 File: <code>%s</code>\n"+
			"➕ Added: <b>%d</b>\n"+
			"⚠️ Rejected: <b>%d</b>\n"+
			"📊 Pool total: <b>%d</b>",
		filename, result.Added, result.Rejected, result.Total,
	)
	sendText(ctx, b, chatID, text, BackInline("proxy_menu"))
	return true
}
