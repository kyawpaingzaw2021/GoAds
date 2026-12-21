#!/bin/bash
# Healthcheck — run via cron every 5 minutes

SERVICE="tgads"
LOG_FILE="/home/goads/tgads/data/healthcheck.log"
TIMESTAMP=$(date '+%Y-%m-%d %H:%M:%S')

# Check service active
if ! systemctl is-active --quiet "$SERVICE"; then
    echo "[$TIMESTAMP] ❌ $SERVICE is NOT active — attempting restart" >> "$LOG_FILE"
    sudo systemctl restart "$SERVICE"
    sleep 5
    if systemctl is-active --quiet "$SERVICE"; then
        echo "[$TIMESTAMP] ✅ Restart successful" >> "$LOG_FILE"
    else
        echo "[$TIMESTAMP] 🔴 Restart FAILED" >> "$LOG_FILE"
    fi
    exit 1
fi

# Check memory
MEM_MB=$(systemctl show -p MemoryCurrent "$SERVICE" | grep -oE '[0-9]+' | head -1)
MEM_MB=$((MEM_MB / 1024 / 1024))
if [ "$MEM_MB" -gt 3072 ]; then
    echo "[$TIMESTAMP] ⚠️ Memory high: ${MEM_MB}MB" >> "$LOG_FILE"
fi

# Check DB integrity
if [ -f /home/goads/tgads/data/tg-ads.sqlite ]; then
    if ! sqlite3 /home/goads/tgads/data/tg-ads.sqlite "PRAGMA quick_check;" | grep -q "ok"; then
        echo "[$TIMESTAMP] ⚠️ DB integrity check failed" >> "$LOG_FILE"
    fi
fi

echo "[$TIMESTAMP] ✅ OK" >> "$LOG_FILE"
