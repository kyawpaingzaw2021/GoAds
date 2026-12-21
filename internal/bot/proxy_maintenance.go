package bot

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"github.com/kyawpaingzaw2021/GoAds/internal/config"
	"github.com/kyawpaingzaw2021/GoAds/internal/db"
	"github.com/kyawpaingzaw2021/GoAds/internal/proxy"
)

const proxyMaintenanceInterval = 12 * time.Hour

// ✅ Concurrency guard — တစ်ချိန်တည်း ၂ ခု မဖြစ်အောင်

func startProxyMaintenance(ctx context.Context, b *tgbot.Bot) {
	go func() {
		if isMaintenanceOverdue() {
			log.Printf("proxy maintenance: overdue — initial run in 2 minutes")
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Minute):
				runProxyMaintenanceOnce(ctx, b)
			}
		}

		ticker := time.NewTicker(proxyMaintenanceInterval)
		defer ticker.Stop()
		log.Printf("proxy maintenance: auto-tick every 12h started")

		for {
			select {
			case <-ctx.Done():
				log.Printf("proxy maintenance: stopped (ctx cancelled)")
				return
			case <-ticker.C:
				runProxyMaintenanceOnce(ctx, b)
			}
		}
	}()
}

func isMaintenanceOverdue() bool {
	if db.DB == nil {
		return false
	}
	var lastTs int64
	err := db.DB.QueryRow(`SELECT COALESCE(MAX(ts), 0) FROM audit_log WHERE action='proxy_auto_maintenance'`).Scan(&lastTs)
	if err != nil {
		return false
	}
	if lastTs == 0 {
		return true
	}
	diff := time.Now().UnixMilli() - lastTs
	return diff > int64(proxyMaintenanceInterval/time.Millisecond)
}

// runProxyMaintenanceOnce — CAS guard ပါ
func runProxyMaintenanceOnce(ctx context.Context, b *tgbot.Bot) {
	// ✅ တစ်ချိန်တည်း run နေပြီးသားဆိုရင် skip
	if !rt.Maintenance.CompareAndSwap(false, true) {
		log.Printf("proxy maintenance: already running — skip")
		return
	}
	defer rt.Maintenance.Store(false)

	// Skip if watcher active
	if rt.JobMgr != nil && rt.JobMgr.IsWatchActive() {
		log.Printf("proxy maintenance: skipped (watcher active)")
		return
	}

	proxies := proxy.LoadProxies(config.ProxiesFile())
	if len(proxies) == 0 {
		log.Printf("proxy maintenance: skipped (empty pool)")
		return
	}

	cfg := config.Get()
	concurrency := cfg.Proxy.Concurrency
	if concurrency < 10 {
		concurrency = 20
	}
	timeout := time.Duration(cfg.Proxy.Timeout) * time.Millisecond
	if timeout < 5*time.Second {
		timeout = 5 * time.Second
	}

	log.Printf("proxy maintenance: starting — %d proxies, conc=%d timeout=%v",
		len(proxies), concurrency, timeout)

	broadcastToSuperAdmins(ctx, b, fmt.Sprintf(
		"🔄 <b>Proxy Auto-Maintenance</b>\n\n"+
			"🔍 Checking <b>%d</b> proxies...\n"+
			"⏱ Timeout: %v · ⚡ Concurrency: %d\n\n"+
			"ပြီးရင် dead တွေကို ဖျက်ပြီး accounts တွေကို auto-reassign လုပ်ပါမယ်",
		len(proxies), timeout, concurrency,
	))

	bgCtx, cancel := context.WithTimeout(ctx, 1*time.Hour)
	defer cancel()

	result, err := proxy.RunMaintenance(bgCtx, config.ProxiesFile(), concurrency, timeout, nil)
	if err != nil {
		log.Printf("proxy maintenance: %v", err)
		broadcastToSuperAdmins(ctx, b, fmt.Sprintf(
			"❌ <b>Proxy Maintenance Failed</b>\n\n%s", err.Error(),
		))
		return
	}

	text := fmt.Sprintf(
		"✅ <b>Proxy Maintenance Complete</b>\n\n"+
			"📊 Total: <b>%d</b>\n"+
			"✅ Alive: <b>%d</b>\n"+
			"❌ Dead: <b>%d</b> (removed)\n"+
			"🔄 Reassigned: <b>%d</b> accounts\n"+
			"⚡ Latency: min %dms / max %dms\n"+
			"⏱ Time: %.0fs",
		result.Total, result.Alive, result.Dead,
		result.Reassigned, result.MinLatency, result.MaxLatency,
		result.ElapsedSec,
	)
	broadcastToSuperAdmins(ctx, b, text)
	log.Printf("proxy maintenance: DONE — total=%d alive=%d dead=%d reassigned=%d",
		result.Total, result.Alive, result.Dead, result.Reassigned)
}

func broadcastToSuperAdmins(ctx context.Context, b *tgbot.Bot, text string) {
	if b == nil {
		return
	}
	for _, id := range config.Get().Bot.SuperAdminIDs {
		_, _ = b.SendMessage(ctx, &tgbot.SendMessageParams{
			ChatID:    id,
			Text:      text,
			ParseMode: models.ParseModeHTML,
		})
	}
}

func handleProxyMaintenanceManual(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	answerCb(ctx, b, update)
	from := userFromUpdate(update)
	if from == nil {
		return
	}
	user, _ := db.GetUser(strconv.FormatInt(from.ID, 10))
	if user == nil || user.Role != "superadmin" {
		return
	}

	// ✅ Manual နှိပ်ချိန် run နေပြီးသားဆိုရင် ချက်ချင်းပြ
	if rt.Maintenance.Load() {
		editOrSend(ctx, b, update, "⚠️ Maintenance run နေတယ် — ပြီးအောင်စောင့်ပါ", BackInline("proxy_menu"))
		return
	}

	if rt.JobMgr != nil && rt.JobMgr.IsWatchActive() {
		editOrSend(ctx, b, update, "⚠️ Watcher run နေတယ် — ရပ်ပြီးမှ ပြန်စမ်းပါ", BackInline("proxy_menu"))
		return
	}

	proxies := proxy.LoadProxies(config.ProxiesFile())
	if len(proxies) == 0 {
		editOrSend(ctx, b, update, "❌ Proxy pool ကွက်လပ်", BackInline("proxy_menu"))
		return
	}

	editOrSend(ctx, b, update, fmt.Sprintf(
		"🛠️ <b>Auto Maintenance Started</b>\n\n"+
			"🔍 %d proxies → check → delete dead → reassign accounts\n\n"+
			"📨 Progress message chat ထဲ ပို့ပါမယ်",
		len(proxies),
	), BackInline("proxy_menu"))

	go runProxyMaintenanceOnce(ctx, b)
}
