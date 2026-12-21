# Architecture

cmd/bot/main.go
│
▼
internal/bot          Telegram bot UI (handlers, menus, callbacks)
│
├──▶ internal/jobs       Job orchestration + live progress
│         │
│         ▼
│    internal/watcher    Ads watching (join/view/react/ads/click)
│         │
│         ▼
├──▶ internal/telegram   gotd/td wrapper (login, proxy dialer, device)
│
├──▶ internal/proxy      Pool, latency tier, maintenance
├──▶ internal/behavior   10 human profiles
├──▶ internal/device     19 device models
├──▶ internal/scheduler  Auto-run timer
├──▶ internal/config     JSON config + paths
└──▶ internal/db         SQLite + batch writers
