# Changelog

## [5.0.0] - 2026-12-21

### Added
- MTProto client (gotd/td v0.180, layer 234) with device fingerprint + SOCKS proxy
- Telegram bot UI (go-telegram/bot) — 30+ handlers, paginated lists, state-driven input
- Session management: phone → code → 2FA login, file-based sessions, concurrent dead check
- Proxy pool: upload (text/CSV), latency tier (fast/medium/slow), round-robin assign, 12h auto-maintenance
- Watcher: join / view / react / sponsored ads watch + click
- 10 human behavior profiles + warmup for accounts <7 days
- Live progress: throttled message edits (10s superadmin / 60s broadcast)
- Scheduler: 1-4h auto-run, persistent across restarts
- Stats: all / per-channel / ads-join, batched DB writes (5s flush)
- Users / quota / channels management
- Backup: JSON (sessions base64), CSV export, JSON import with session restore
- systemd unit + cron (daily backup, 5-min healthcheck)
- 28 unit tests across 6 packages

### Security
- Session files chmod 0600
- Ownership checks on session delete
- Private-chat-only user add
- `config.json`, `.env`, `data/` gitignored

### Fixed
- `isFloodWait` now catches `FLOOD_PREMIUM_WAIT_*` and `FLOOD_TEST_PHONE_WAIT_*`
- Multi-superadmin progress edits (per-chat message ID tracking)
- Dead accounts filtered from watcher runs
- Empty proxy results filtered from latency batch writes
