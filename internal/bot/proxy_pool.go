package bot

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/proxy"
)

// ═══════════════════════════════════════════════════════════
// handleProxyMenu — proxy sub-menu
// ═══════════════════════════════════════════════════════════

func handleProxyMenu(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)

	text := "🎯 <b>PROXY</b>\n\n⚠️ socks5h / socks5 / socks4 သာ"

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "📤 Upload File", CallbackData: "proxy_upload"}},
			{{Text: "🎯 Proxy Pool", CallbackData: "proxy_pool"}},
			{{Text: "🔍 Check All", CallbackData: "proxy_check_all"}},
			{{Text: "🛠️ Auto Maintenance", CallbackData: "proxy_maintenance"}},
			{{Text: "🔄 Reassign", CallbackData: "proxy_reassign"}},
			{{Text: "🔙 Back", CallbackData: "menu_back"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// ═══════════════════════════════════════════════════════════
// handleProxyPool — stats + tier counts
// ═══════════════════════════════════════════════════════════

func handleProxyPool(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	proxies := proxy.LoadProxies(config.ProxiesFile())
	stats := proxy.Stats(proxies)
	deadList, _ := db.ListDeadProxies()
	pool := proxy.BuildTierPool(config.ProxiesFile())

	var sb strings.Builder
	sb.WriteString("🎯 <b>PROXY POOL</b>\n\n")
	sb.WriteString(fmt.Sprintf("📊 Total: <b>%d</b>\n", stats.Total))
	if len(deadList) > 0 {
		sb.WriteString(fmt.Sprintf("❌ Dead: <b>%d</b>\n", len(deadList)))
	}
	if stats.Total > 0 {
		sb.WriteString("\n<b>Tiers:</b>\n")
		sb.WriteString(fmt.Sprintf("  🚀 fast   : %d\n", len(pool.Fast)))
		sb.WriteString(fmt.Sprintf("  ⚡ medium : %d\n", len(pool.Medium)))
		sb.WriteString(fmt.Sprintf("  🐢 slow   : %d\n", len(pool.Slow)))
		sb.WriteString(fmt.Sprintf("  ❓ other  : %d\n", len(pool.Other)))
	}
	if stats.Total > 10 {
		sb.WriteString("\n<b>Sample (first 10):</b>\n")
		for i := 0; i < 10; i++ {
			sb.WriteString(fmt.Sprintf("  <code>%s</code>\n", truncateProxy(proxies[i], 45)))
		}
	} else if stats.Total > 0 {
		sb.WriteString("\n<b>All:</b>\n")
		for _, p := range proxies {
			sb.WriteString(fmt.Sprintf("  <code>%s</code>\n", p))
		}
	} else {
		sb.WriteString("\n⚠️ Proxy မရှိ — Upload File နှိပ်ပြီး ထည့်ပါ")
	}

	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "📤 Upload", CallbackData: "proxy_upload"}, {Text: "🔄 Reassign", CallbackData: "proxy_reassign"}},
			{{Text: "🔍 Check All", CallbackData: "proxy_check_all"}},
			{{Text: "🔙 Back", CallbackData: "proxy_menu"}},
		},
	}
	editOrSend(ctx, b, update, sb.String(), kb)
}

func truncateProxy(p string, max int) string {
	if len(p) <= max {
		return p
	}
	return p[:max] + "…"
}

// ═══════════════════════════════════════════════════════════
// handleProxyReassign — confirm dialog
// ═══════════════════════════════════════════════════════════

func handleProxyReassign(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	proxies := proxy.LoadProxies(config.ProxiesFile())
	accs, _ := db.ListAccounts()

	if len(proxies) == 0 {
		editOrSend(ctx, b, update, "❌ Proxy pool ကွက်လပ် — အရင် Upload လုပ်ပါ", BackInline("proxy_menu"))
		return
	}
	if len(accs) == 0 {
		editOrSend(ctx, b, update, "❌ Account မရှိပါ", BackInline("proxy_menu"))
		return
	}

	text := fmt.Sprintf(
		"🔄 <b>REASSIGN PROXY</b>\n\n"+
			"👤 Accounts: <b>%d</b>\n"+
			"🌐 Proxies: <b>%d</b>\n\n"+
			"Round-Robin နဲ့ ဖြန့်ဝေမယ်။\n"+
			"⚠️ လက်ရှိ Proxy အားလုံး အစားထိုးခံရမယ်။\n\n"+
			"သေချာပါသလား?",
		len(accs), len(proxies),
	)
	kb := &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: "✅ Confirm", CallbackData: "proxy_reassign_do"}, {Text: "❌ Cancel", CallbackData: "proxy_menu"}},
		},
	}
	editOrSend(ctx, b, update, text, kb)
}

// ═══════════════════════════════════════════════════════════
// handleProxyReassignDo — round-robin assign
// ═══════════════════════════════════════════════════════════

func handleProxyReassignDo(ctx context.Context, b *tgbot.Bot, update *models.Update) {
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

	proxies := proxy.LoadProxies(config.ProxiesFile())
	accs, _ := db.ListAccounts()
	if len(proxies) == 0 || len(accs) == 0 {
		editOrSend(ctx, b, update, "❌ Pool/accounts empty", BackInline("proxy_menu"))
		return
	}

	assigned := 0
	for i, acc := range accs {
		p := proxies[i%len(proxies)]
		if err := db.UpdateAccountProxy(acc.Phone, p); err == nil {
			assigned++
		}
	}

	_ = db.Audit("proxy_reassign", userID, map[string]any{"count": assigned})

	text := fmt.Sprintf("✅ <b>Reassign complete</b>\n\n👤 <b>%d</b> accounts → proxy assign ပြီး", assigned)
	editOrSend(ctx, b, update, text, BackInline("proxy_menu"))
}

// ═══════════════════════════════════════════════════════════
// handleProxyCheckAll — 20 concurrency, 5s timeout, live progress
// ═══════════════════════════════════════════════════════════

func handleProxyCheckAll(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || (user.Role != "admin" && user.Role != "superadmin") {
		return
	}

	proxies := proxy.LoadProxies(config.ProxiesFile())
	if len(proxies) == 0 {
		editOrSend(ctx, b, update, "❌ Proxy pool ကွက်လပ်", BackInline("proxy_menu"))
		return
	}

	// Message ID to edit for progress
	var chatID int64
	var msgID int
	if msg := cbMsg(update); msg != nil {
		chatID = msg.Chat.ID
		msgID = msg.ID
	}
	if chatID == 0 {
		editOrSend(ctx, b, update, "❌ message not found", BackInline("proxy_menu"))
		return
	}

	// Initial message
	_, _ = b.EditMessageText(ctx, &tgbot.EditMessageTextParams{
		ChatID:      chatID,
		MessageID:   msgID,
		Text:        fmt.Sprintf("🔍 <b>Checking %d proxies...</b>\n\n⚠️ ခဏစောင့်ပါ (5s timeout, 20 concurrency)", len(proxies)),
		ParseMode:   models.ParseModeHTML,
		ReplyMarkup: BackInline("proxy_menu"),
	})

	// Background check
	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()

		lastUpdate := time.Now()
		lastDone := 0

		updateMsg := func(done, total int) {
			// Throttle: 5s or last item
			if time.Since(lastUpdate) < 5*time.Second && done < total {
				return
			}
			if done == lastDone {
				return
			}
			lastUpdate = time.Now()
			lastDone = done

			pct := 0
			if total > 0 {
				pct = done * 100 / total
			}
			bar := proxyProgressBar(done, total, 12)
			text := fmt.Sprintf(
				"🔍 <b>Checking...</b>\n\n"+
					"🔄 Progress: <b>%d</b> / %d (%d%%)\n"+
					"%s\n\n"+
					"⏱ Timeout: 5s  ⚡ Concurrency: 20",
				done, total, pct, bar,
			)
			_, _ = b.EditMessageText(bgCtx, &tgbot.EditMessageTextParams{
				ChatID:      chatID,
				MessageID:   msgID,
				Text:        text,
				ParseMode:   models.ParseModeHTML,
				ReplyMarkup: BackInline("proxy_menu"),
			})
		}

		// 20 concurrency, 5s timeout, live progress
		results := proxy.CheckAll(bgCtx, proxies, 20, 5*time.Second, updateMsg)

		alive, dead := 0, 0
		minLat, maxLat := 0, 0
		updates := make([]db.ProxyLatencyUpdate, 0, len(results))
		for _, r := range results {
			if r.Proxy == "" {
				continue
			}
			if r.OK {
				alive++
				updates = append(updates, db.ProxyLatencyUpdate{Proxy: r.Proxy, Latency: r.Latency, Dead: false})
				if minLat == 0 || r.Latency < minLat {
					minLat = r.Latency
				}
				if r.Latency > maxLat {
					maxLat = r.Latency
				}
			} else {
				dead++
				updates = append(updates, db.ProxyLatencyUpdate{Proxy: r.Proxy, Latency: 0, Dead: true})
			}
		}
		logErr(db.UpsertProxyLatencies(updates), "UpsertProxyLatencies")

		_ = db.Audit("proxy_check", "system", map[string]any{
			"total": len(proxies), "alive": alive, "dead": dead,
		})

		// Final message
		var finalText strings.Builder
		finalText.WriteString("✅ <b>CHECK COMPLETE</b>\n\n")
		finalText.WriteString(fmt.Sprintf("📊 Total: <b>%d</b>\n", len(proxies)))
		finalText.WriteString(fmt.Sprintf("✅ Alive: <b>%d</b>\n", alive))
		finalText.WriteString(fmt.Sprintf("❌ Dead: <b>%d</b>\n", dead))
		if alive > 0 {
			finalText.WriteString(fmt.Sprintf("⚡ Latency: min %dms / max %dms\n", minLat, maxLat))
		}

		_, _ = b.EditMessageText(bgCtx, &tgbot.EditMessageTextParams{
			ChatID:      chatID,
			MessageID:   msgID,
			Text:        finalText.String(),
			ParseMode:   models.ParseModeHTML,
			ReplyMarkup: &models.InlineKeyboardMarkup{
				InlineKeyboard: [][]models.InlineKeyboardButton{
					{{Text: "🎯 Pool", CallbackData: "proxy_pool"}, {Text: "🔄 Reassign", CallbackData: "proxy_reassign"}},
					{{Text: "🔙 Back", CallbackData: "proxy_menu"}},
				},
			},
		})
	}()
}

func proxyProgressBar(done, total, width int) string {
	if total <= 0 {
		return strings.Repeat("⬜", width)
	}
	filled := done * width / total
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	return strings.Repeat("🟩", filled) + strings.Repeat("⬜", width-filled)
}
