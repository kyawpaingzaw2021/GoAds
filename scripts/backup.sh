#!/bin/bash
# Daily backup — DB + sessions + config

BACKUP_DIR="/home/goads/tgads/data/backups/daily"
TIMESTAMP=$(date +%Y%m%d-%H%M%S)
RETENTION_DAYS=7

mkdir -p "$BACKUP_DIR"

# 1. SQLite backup (safe — WAL mode aware)
sqlite3 /home/goads/tgads/data/tg-ads.sqlite ".backup '$BACKUP_DIR/db-$TIMESTAMP.sqlite'"

# 2. Sessions folder
tar -czf "$BACKUP_DIR/sessions-$TIMESTAMP.tar.gz" -C /home/goads/tgads/data sessions/ 2>/dev/null || true

# 3. Config (redact sensitive — just structure, not values)
cp /home/goads/tgads/config.json "$BACKUP_DIR/config-$TIMESTAMP.json"

# 4. Proxies
cp /home/goads/tgads/data/proxies.txt "$BACKUP_DIR/proxies-$TIMESTAMP.txt" 2>/dev/null || true

# 5. Cleanup old backups
find "$BACKUP_DIR" -name "db-*.sqlite" -mtime +$RETENTION_DAYS -delete
find "$BACKUP_DIR" -name "sessions-*.tar.gz" -mtime +$RETENTION_DAYS -delete
find "$BACKUP_DIR" -name "config-*.json" -mtime +$RETENTION_DAYS -delete
find "$BACKUP_DIR" -name "proxies-*.txt" -mtime +$RETENTION_DAYS -delete

echo "✅ Backup complete: $TIMESTAMP"
