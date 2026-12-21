# Deployment

See the **Deployment (systemd)** section in the main README for the full unit file.

## Quick reference

```bash
# Build
go build -o bin/bot ./cmd/bot/

# Service
sudo systemctl daemon-reload
sudo systemctl enable --now tgads
sudo systemctl status tgads

# Logs
sudo journalctl -u tgads -f

# Cron
crontab -e
# 0 3 * * * /home/goads/tgads/scripts/backup.sh >> /home/goads/tgads/data/backups/backup.log 2>&1
# */5 * * * * /home/goads/tgads/scripts/healthcheck.sh

# Update flow
go test -p 1 ./internal/...
go build -o bin/bot ./cmd/bot/
sudo systemctl restart tgads
Item Value
RAM ~24 MB idle/account → ~250-500 MB @ concurrency 25
Cycle ~20 min (1000 ÷ 25 × 30s)
Proxies 1000-2000 (residential recommended)
Schedule 2h (set via bot)
