# TG Ads Watcher v5 (Go)

High-performance Telegram ads automation bot — built in Go for scale (1000+ accounts on a single VPS).

## ⚠️ Disclaimer

This project is provided **for educational and research purposes only**.
It demonstrates Telegram MTProto automation, session management, proxy pooling,
and human-like behavior simulation.

**The authors do not encourage or endorse:**
- Spamming, fake engagement, or artificially inflating views/reactions
- Violating [Telegram's Terms of Service](https://telegram.org/tos)
- Clicking sponsored ads without genuine interest (ad fraud)

Users are solely responsible for how they use this software.
Use it only on accounts you own and in compliance with all applicable laws
and platform policies. The authors assume no liability for account bans,
legal consequences, or damages resulting from use of this software.

## Features

- **MTProto Client** — `gotd/td` v0.180 (API layer 234), device fingerprint, SOCKS5 proxy support
- **Bot UI** — `go-telegram/bot` with inline keyboards, paginated lists, state-driven input
- **Session Management** — phone → code → 2FA login, file-based sessions, dead detection
- **Proxy Pool** — upload (text/CSV), latency-tier pick (fast/medium/slow), round-robin assign, 12h auto-maintenance
- **Watcher** — join channels, view posts, send reactions, watch/click sponsored ads
- **Human Behavior** — 10 profiles (fast_scroller, cautious_reader, reactor, clicker, browser, ...), warmup for new accounts
- **Live Progress** — throttled Telegram message edits (10s superadmin / 60s broadcast)
- **Scheduler** — 1–4h auto-run, persistent across restarts
- **Stats** — all/per-channel/ads-join, batched DB writes (5s flush)
- **Users / Quota** — 3 roles (superadmin / admin / user), per-user session quota
- **Backup** — JSON (sessions base64-encoded), CSV export, JSON import
- **Production** — systemd service, cron backup + healthcheck, graceful shutdown, DB retention

## Requirements

- Go 1.26+
- Linux VPS (2GB RAM minimum for up to 500 accounts; 8GB for 1000+)
- Telegram API credentials ([my.telegram.org/apps](https://my.telegram.org/apps))
- Bot token from [@BotFather](https://t.me/BotFather)
- SOCKS5/4 proxies (1:1 to 1:2 account:proxy ratio recommended)

## Installation

```bash
git clone https://github.com/kyawpaingzaw2021/GoAds.git
cd tgads

# Configure
cp config.json.example config.json
cp .env.example .env

# Edit config.json — fill apiId, apiHash, bot.token, superAdminIds
nano config.json

# Build
go build -o bin/bot ./cmd/bot/

# Run (manual)
./bin/bot
