package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

// Init opens SQLite, applies pragmas, runs schema migration.
func Init(dataDir string) error {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join(dataDir, "tg-ads.sqlite")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("sql.Open: %w", err)
	}

	// SQLite = single writer. One connection is safest for modernc driver.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	for _, p := range []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA synchronous = NORMAL",
		"PRAGMA foreign_keys = ON",
		"PRAGMA busy_timeout = 5000",
		"PRAGMA cache_size = -16000",
		"PRAGMA temp_store = MEMORY",
		"PRAGMA journal_size_limit = 67108864",
	} {
		if _, err := db.Exec(p); err != nil {
			return fmt.Errorf("pragma %q: %w", p, err)
		}
	}

	DB = db
	if err := migrate(); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	// ✅ Stale runs from previous process (bot restarted mid-run)
	_, _ = DB.Exec(`UPDATE runs SET status='failed', error='bot restarted', finished_at=? WHERE status='running'`, time.Now().UnixMilli())

	return nil
}

func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

func migrate() error {
	const schema = `
CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,
  username TEXT,
  first_name TEXT,
  last_name TEXT,
  role TEXT NOT NULL DEFAULT 'user',
  session_quota INTEGER DEFAULT 20,
  added_at INTEGER,
  added_by TEXT,
  last_seen INTEGER
);

CREATE TABLE IF NOT EXISTS behavior_profiles (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT UNIQUE NOT NULL,
  profile_json TEXT NOT NULL,
  is_warmup INTEGER DEFAULT 0,
  created_at INTEGER
);

CREATE TABLE IF NOT EXISTS accounts (
  phone TEXT PRIMARY KEY,
  session_encrypted TEXT NOT NULL,
  proxy TEXT,
  proxy_assigned_at INTEGER,
  proxy_assigned_by TEXT,
  owner_id TEXT,
  device_model TEXT,
  device_system TEXT,
  device_app_version TEXT,
  device_lang TEXT,
  device_assigned_at INTEGER,
  device_last_update_at INTEGER,
  behavior_profile_id INTEGER,
  behavior_assigned_at INTEGER,
  warmup_started_at INTEGER,
  status TEXT DEFAULT 'active',
  health_score INTEGER DEFAULT 100,
  consecutive_fails INTEGER DEFAULT 0,
  last_fail_at INTEGER,
  last_success_at INTEGER,
  last_error TEXT,
  created_at INTEGER,
  last_run_at INTEGER,
  user_agent TEXT
);
CREATE INDEX IF NOT EXISTS idx_accounts_owner ON accounts(owner_id);
CREATE INDEX IF NOT EXISTS idx_accounts_status ON accounts(status);

CREATE TABLE IF NOT EXISTS channels (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT UNIQUE NOT NULL,
  owner_id TEXT,
  added_at INTEGER
);

CREATE TABLE IF NOT EXISTS runs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  type TEXT NOT NULL,
  mode TEXT DEFAULT 'manual',
  actor_id TEXT,
  status TEXT DEFAULT 'pending',
  total_items INTEGER DEFAULT 0,
  done_items INTEGER DEFAULT 0,
  failed_items INTEGER DEFAULT 0,
  started_at INTEGER,
  finished_at INTEGER,
  result_json TEXT,
  error TEXT
);

CREATE TABLE IF NOT EXISTS run_progress (
  run_id INTEGER,
  item_key TEXT,
  status TEXT,
  result_json TEXT,
  updated_at INTEGER,
  PRIMARY KEY (run_id, item_key)
);

CREATE TABLE IF NOT EXISTS stats_daily (
  date TEXT,
  channel TEXT,
  owner_id TEXT,
  joined INTEGER DEFAULT 0,
  views INTEGER DEFAULT 0,
  reactions INTEGER DEFAULT 0,
  ads_viewed INTEGER DEFAULT 0,
  clicks INTEGER DEFAULT 0,
  ads_joined INTEGER DEFAULT 0,
  PRIMARY KEY (date, channel, owner_id)
);

CREATE TABLE IF NOT EXISTS proxy_latency (
  proxy TEXT PRIMARY KEY,
  latency_ms INTEGER,
  is_dead INTEGER DEFAULT 0,
  checked_at INTEGER
);

CREATE TABLE IF NOT EXISTS audit_log (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  action TEXT NOT NULL,
  actor TEXT,
  meta_json TEXT
);
`
	_, err := DB.Exec(schema)
	if err != nil {
		return err
	}

	// ✅ Migration: stats_daily.shares (for share feature)
	var hasShares int
	_ = DB.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('stats_daily') WHERE name='shares'`).Scan(&hasShares)
	if hasShares == 0 {
		if _, err := DB.Exec(`ALTER TABLE stats_daily ADD COLUMN shares INTEGER DEFAULT 0`); err != nil {
			return fmt.Errorf("add shares column: %w", err)
		}
	}

	return nil
}

// ═══════════════════════════════════════════════════════════
// Batch writer — 1000 accounts အတွက်
// RecordSuccess/RecordFail ကို channel ကနေ စုပြီး 5 sec/500 rows မှာ flush
// ═══════════════════════════════════════════════════════════

type accountUpdate struct {
	phone   string
	success bool
	errMsg  string
}

var (
	batchCh   chan accountUpdate
	batchOnce sync.Once
)

// StartBatchWriter — main() မှာ တစ်ခါ ခေါ်ရမယ်
func StartBatchWriter() {
	batchOnce.Do(func() {
		batchCh = make(chan accountUpdate, 10000)
		statsCh = make(chan statsItem, 10000)
		go batchLoop()
		go statsLoop()
		go cleanupLoop()
	})
}

func batchLoop() {
	const batchSize = 500
	batch := make([]accountUpdate, 0, batchSize)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 || DB == nil {
			return
		}
		tx, err := DB.Begin()
		if err != nil {
			return
		}
		now := time.Now().UnixMilli()
		for _, u := range batch {
			if u.success {
				tx.Exec(`UPDATE accounts
					SET consecutive_fails = 0,
					    last_success_at = ?,
					    health_score = MIN(100, health_score + 2),
					    last_run_at = ?
					WHERE phone = ?`, now, now, u.phone)
			} else {
				tx.Exec(`UPDATE accounts
					SET consecutive_fails = consecutive_fails + 1,
					    last_fail_at = ?,
					    last_error = ?,
					    health_score = MAX(0, health_score - 5),
					    last_run_at = ?
					WHERE phone = ?`, now, u.errMsg, now, u.phone)
			}
		}
		tx.Commit()
		batch = batch[:0]
	}

	for {
		select {
		case u := <-batchCh:
			batch = append(batch, u)
			if len(batch) >= batchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

// RecordSuccess — batch queue ထဲ ထည့်။ channel full ဖြစ်ရင် direct write
func RecordSuccess(phone string) {
	if batchCh != nil {
		select {
		case batchCh <- accountUpdate{phone: phone, success: true}:
			return
		default:
		}
	}
	now := time.Now().UnixMilli()
	DB.Exec(`UPDATE accounts
		SET consecutive_fails = 0,
		    last_success_at = ?,
		    health_score = MIN(100, health_score + 2),
		    last_run_at = ?
		WHERE phone = ?`, now, now, phone)
}

func RecordFail(phone, errMsg string) {
	if batchCh != nil {
		select {
		case batchCh <- accountUpdate{phone: phone, success: false, errMsg: errMsg}:
			return
		default:
		}
	}
	now := time.Now().UnixMilli()
	DB.Exec(`UPDATE accounts
		SET consecutive_fails = consecutive_fails + 1,
		    last_fail_at = ?,
		    last_error = ?,
		    health_score = MAX(0, health_score - 5),
		    last_run_at = ?
		WHERE phone = ?`, now, errMsg, now, phone)
}
