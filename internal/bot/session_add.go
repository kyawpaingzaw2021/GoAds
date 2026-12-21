package bot

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/device"
	"github.com/kyawpaingzaw2021/GoAds/internal/proxy"
	"github.com/kyawpaingzaw2021/GoAds/internal/telegram"
)

// ═══════════════════════════════════════════════════════════
// handleSessionAdd — callback OR reply button "🔐 Create Session"
// ═══════════════════════════════════════════════════════════

func handleSessionAdd(ctx context.Context, b *tgbot.Bot, update *models.Update) {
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

	// Quota check
	used, _ := db.CountByOwner(userID)
	unlimited := user.Role == "admin" || user.Role == "superadmin" || user.SessionQuota == -1
	if !unlimited && used >= user.SessionQuota {
		text := fmt.Sprintf(
			"⛔ <b>SESSION QUOTA FULL</b>\n\n📊 Used: <b>%d</b> / %d\n\nAdmin ကို ဆက်သွယ်ပါ",
			used, user.SessionQuota,
		)
		editOrSend(ctx, b, update, text, BackInline("menu_back"))
		return
	}

	// Warning if near limit
	warn := ""
	if !unlimited && user.SessionQuota > 0 {
		remaining := user.SessionQuota - used
		threshold := int(float64(user.SessionQuota) * 0.2)
		if threshold < 2 {
			threshold = 2
		}
		if remaining <= threshold {
			warn = fmt.Sprintf("⚠️ Quota နီးပါပြီ — Remaining: <b>%d</b>\n\n", remaining)
		}
	}

	SetState(userID, &State{Action: "session_phone"})

	text := fmt.Sprintf(
		"🔐 <b>SESSION ဖန်တီး</b>\n\n%s📞 Phone ပို့ပါ\nဥပမာ: <code>+959789456123</code>\n\n❌ /cancel",
		warn,
	)
	editOrSend(ctx, b, update, text, BackCancelInline("menu_back"))
}

// ═══════════════════════════════════════════════════════════
// handleSessionInput — dispatch based on state.Action
// ═══════════════════════════════════════════════════════════

func handleSessionInput(ctx context.Context, b *tgbot.Bot, update *models.Update, state *State) bool {
	if update.Message == nil || update.Message.Text == "" {
		return false
	}
	text := strings.TrimSpace(update.Message.Text)
	userID := strconv.FormatInt(update.Message.From.ID, 10)
	chatID := update.Message.Chat.ID

	switch state.Action {
	case "session_phone":
		return handleSessionPhone(ctx, b, userID, chatID, text)
	case "session_code":
		return handleSessionCode(ctx, b, userID, chatID, text, state)
	case "session_password":
		return handleSessionPassword(ctx, b, userID, chatID, text, state)
	}
	return false
}

// ═══════════════════════════════════════════════════════════
// handleSessionPhone — Step 1: validate phone → SendCode
// ═══════════════════════════════════════════════════════════

func handleSessionPhone(ctx context.Context, b *tgbot.Bot, userID string, chatID int64, text string) bool {
	if !isPhone(text) {
		sendText(ctx, b, chatID, "❌ Phone မမှန် — ဥပမာ: +959789456123", nil)
		return true
	}

	// ✅ Duplicate check — BOTH formats (+ and without +)
	dup := false
	var dupPhone string
	if acc, _ := db.GetAccount(text); acc != nil {
		dup = true
		dupPhone = text
	} else if strings.HasPrefix(text, "+") {
		noPlus := strings.TrimPrefix(text, "+")
		if acc, _ := db.GetAccount(noPlus); acc != nil {
			dup = true
			dupPhone = noPlus
		}
	} else {
		withPlus := "+" + text
		if acc, _ := db.GetAccount(withPlus); acc != nil {
			dup = true
			dupPhone = withPlus
		}
	}
	if dup {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("⏭️ %s ရှိပြီးသား", dupPhone), nil)
		return true
	}

	// Pick device
	dev := device.PickDevice()

	// Pick proxy (tier-based)
	pool := proxy.BuildTierPool(config.ProxiesFile())
	proxyURL, hasProxy := pool.Pick(nil)

	if hasProxy {
		sendText(ctx, b, chatID, fmt.Sprintf(
			"🌐 Proxy: <code>%s</code> (auto)\n📱 Device: <b>%s</b>",
			proxyURL, dev.Model,
		), nil)
	} else {
		sendText(ctx, b, chatID, fmt.Sprintf(
			"⚠️ Proxy pool ကွက်လပ် — Proxy မပါဘဲ ဆက်သွားမည်\n📱 Device: <b>%s</b>",
			dev.Model,
		), nil)
	}

	// Send verification code
	sendCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	res, err := telegram.SendCode(sendCtx, text, dev, proxyURL)
	if err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ Code ပို့မှု error: %s", errShort(err)), nil)
		return true
	}

	// Save state for next step
	SetState(userID, &State{
		Action:        "session_code",
		Phone:         text,
		Proxy:         proxyURL,
		DeviceModel:   dev.Model,
		DeviceSystem:  dev.System,
		DeviceApp:     dev.App,
		DeviceLang:    dev.Lang,
		PhoneCodeHash: res.PhoneCodeHash,
	})

	sendText(ctx, b, chatID, fmt.Sprintf(
		"💬 <b>Telegram မှ Code ပို့ပါ</b>\n\n📨 Delivery: <b>%s</b>\n⏱ Resend timeout: %ds",
		res.Type, res.Timeout,
	), BackCancelInline("menu_back"))
	return true
}

// ═══════════════════════════════════════════════════════════
// handleSessionCode — Step 2: verify code
// ═══════════════════════════════════════════════════════════

func handleSessionCode(ctx context.Context, b *tgbot.Bot, userID string, chatID int64, text string, state *State) bool {
	if !isCode(text) {
		sendText(ctx, b, chatID, "❌ Code မမှန် (4-7 digits)", nil)
		return true
	}

	dev := device.Device{
		Model:  state.DeviceModel,
		System: state.DeviceSystem,
		App:    state.DeviceApp,
		Lang:   state.DeviceLang,
	}

	signCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	res, err := telegram.SignIn(signCtx, state.Phone, text, state.PhoneCodeHash, dev, state.Proxy)
	if err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ Code error: %s", errShort(err)), nil)
		return true
	}

	if res.PasswordNeeded {
		SetState(userID, &State{
			Action:       "session_password",
			Phone:        state.Phone,
			Proxy:        state.Proxy,
			DeviceModel:  dev.Model,
			DeviceSystem: dev.System,
			DeviceApp:    dev.App,
			DeviceLang:   dev.Lang,
		})
		sendText(ctx, b, chatID, "🔐 <b>2FA Password ပို့ပါ</b>", BackCancelInline("menu_back"))
		return true
	}

	if res.SignUpRequired {
		ClearState(userID)
		sendText(ctx, b, chatID, "⚠️ Account မရှိပါ — Telegram မှာ အရင် register လုပ်ပါ", nil)
		return true
	}

	if res.Success {
		finishSession(ctx, b, userID, chatID, state, dev)
		return true
	}

	ClearState(userID)
	sendText(ctx, b, chatID, "❌ Login မဖြစ်နိုင်ပါ", nil)
	return true
}

// ═══════════════════════════════════════════════════════════
// handleSessionPassword — Step 3: 2FA password
// ═══════════════════════════════════════════════════════════

func handleSessionPassword(ctx context.Context, b *tgbot.Bot, userID string, chatID int64, text string, state *State) bool {
	dev := device.Device{
		Model:  state.DeviceModel,
		System: state.DeviceSystem,
		App:    state.DeviceApp,
		Lang:   state.DeviceLang,
	}

	pwdCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	if err := telegram.Password(pwdCtx, state.Phone, text, dev, state.Proxy); err != nil {
		ClearState(userID)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ Password error: %s", errShort(err)), nil)
		return true
	}

	finishSession(ctx, b, userID, chatID, state, dev)
	return true
}

// ═══════════════════════════════════════════════════════════
// finishSession — persist account to DB
// ═══════════════════════════════════════════════════════════

func finishSession(ctx context.Context, b *tgbot.Bot, userID string, chatID int64, state *State, dev device.Device) {
	ua := device.UserAgentFor(dev)

	// Session file is at data/sessions/{phone}.session (auto-saved by gotd)
	acc := &db.Account{
		Phone:            state.Phone,
		SessionEncrypted: "sessions/" + state.Phone + ".session",
		Proxy:            state.Proxy,
		OwnerID:          userID,
		DeviceModel:      dev.Model,
		DeviceSystem:     dev.System,
		DeviceAppVersion: dev.App,
		DeviceLang:       dev.Lang,
		UserAgent:        ua,
	}

	if err := db.InsertAccount(acc); err != nil {
		log.Printf("insertAccount: %v", err)
		sendText(ctx, b, chatID, fmt.Sprintf("❌ Save error: %s", err.Error()), nil)
		return
	}

	ClearState(userID)
	_ = db.Audit("session_add", userID, map[string]any{
		"phone":    state.Phone,
		"hasProxy": state.Proxy != "",
		"device":   dev.Model,
	})

	used, _ := db.CountByOwner(userID)
	total, _ := db.CountAccounts()
	user, _ := db.GetUser(userID)

	proxyStr := state.Proxy
	if proxyStr == "" {
		proxyStr = "none"
	}

	text := fmt.Sprintf(
		"✅ <b>Session ဖန်တီးပြီး</b>\n\n"+
			"📞 <code>%s</code>\n"+
			"🌐 Proxy: <code>%s</code>\n"+
			"📱 Device: <b>%s</b> (%s)\n"+
			"📊 My sessions: <b>%d</b>\n"+
			"🗄 Total: <b>%d</b>",
		state.Phone, proxyStr, dev.Model, dev.System, used, total,
	)

	var kb *models.ReplyKeyboardMarkup
	if user != nil {
		kb = ReplyKeyboardFor(user.Role)
	}
	sendText(ctx, b, chatID, text, kb)
}

// ═══════════════════════════════════════════════════════════
// Validators
// ═══════════════════════════════════════════════════════════

func isPhone(s string) bool {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	if len(s) < 7 || len(s) > 15 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func isCode(s string) bool {
	if len(s) < 4 || len(s) > 7 {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func errShort(err error) string {
	s := err.Error()
	if len(s) > 100 {
		return s[:100] + "..."
	}
	return s
}

// sendText — HTML message helper
func sendText(ctx context.Context, b *tgbot.Bot, chatID int64, text string, kb any) {
	params := &tgbot.SendMessageParams{
		ChatID:    chatID,
		Text:      text,
		ParseMode: models.ParseModeHTML,
	}
	if kb != nil {
		params.ReplyMarkup = kb
	}
	_, _ = b.SendMessage(ctx, params)
}
