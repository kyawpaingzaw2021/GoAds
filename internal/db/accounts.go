package db

import (
	"database/sql"
	"time"
)

type Account struct {
	Phone              string
	SessionEncrypted   string
	Proxy              string
	ProxyAssignedAt    int64
	ProxyAssignedBy    string
	OwnerID            string
	DeviceModel        string
	DeviceSystem       string
	DeviceAppVersion   string
	DeviceLang         string
	DeviceAssignedAt   int64
	DeviceLastUpdateAt int64
	BehaviorProfileID  int64
	BehaviorAssignedAt int64
	WarmupStartedAt    int64
	Status             string
	HealthScore        int
	ConsecutiveFails   int
	LastFailAt         int64
	LastSuccessAt      int64
	LastError          string
	CreatedAt          int64
	LastRunAt          int64
	UserAgent          string
}

const accountCols = `phone, session_encrypted, proxy, proxy_assigned_at, proxy_assigned_by,
owner_id, device_model, device_system, device_app_version, device_lang,
device_assigned_at, device_last_update_at, behavior_profile_id, behavior_assigned_at,
warmup_started_at, status, health_score, consecutive_fails, last_fail_at, last_success_at,
last_error, created_at, last_run_at, user_agent`

func scanAccount(s interface{ Scan(...any) error }) (*Account, error) {
	var a Account
	var proxy, proxyBy, owner, model, system, app, lang, lastErr, ua, status sql.NullString
	var proxyAt, devAt, devLastUp, behID, behAt, warmup, lastFail, lastSucc, created, lastRun, health, fails sql.NullInt64

	err := s.Scan(
		&a.Phone, &a.SessionEncrypted, &proxy, &proxyAt, &proxyBy,
		&owner, &model, &system, &app, &lang, &devAt, &devLastUp,
		&behID, &behAt, &warmup, &status, &health, &fails,
		&lastFail, &lastSucc, &lastErr, &created, &lastRun, &ua,
	)
	if err != nil {
		return nil, err
	}

	a.Proxy = proxy.String
	a.ProxyAssignedAt = proxyAt.Int64
	a.ProxyAssignedBy = proxyBy.String
	a.OwnerID = owner.String
	a.DeviceModel = model.String
	a.DeviceSystem = system.String
	a.DeviceAppVersion = app.String
	a.DeviceLang = lang.String
	a.DeviceAssignedAt = devAt.Int64
	a.DeviceLastUpdateAt = devLastUp.Int64
	a.BehaviorProfileID = behID.Int64
	a.BehaviorAssignedAt = behAt.Int64
	a.WarmupStartedAt = warmup.Int64
	a.Status = status.String
	a.HealthScore = int(health.Int64)
	a.ConsecutiveFails = int(fails.Int64)
	a.LastFailAt = lastFail.Int64
	a.LastSuccessAt = lastSucc.Int64
	a.LastError = lastErr.String
	a.CreatedAt = created.Int64
	a.LastRunAt = lastRun.Int64
	a.UserAgent = ua.String

	return &a, nil
}

func GetAccount(phone string) (*Account, error) {
	row := DB.QueryRow(`SELECT `+accountCols+` FROM accounts WHERE phone = ?`, phone)
	a, err := scanAccount(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return a, err
}

func ListAccounts() ([]*Account, error) {
	rows, err := DB.Query(`SELECT ` + accountCols + ` FROM accounts ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Account
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ListAccountsLite — session_encrypted မပါ။ UI listing အတွက် မြန်
func ListAccountsLite() ([]*Account, error) {
	rows, err := DB.Query(`SELECT
		phone, '', proxy, proxy_assigned_at, proxy_assigned_by,
		owner_id, device_model, device_system, device_app_version, device_lang,
		device_assigned_at, device_last_update_at, behavior_profile_id, behavior_assigned_at,
		warmup_started_at, status, health_score, consecutive_fails, last_fail_at, last_success_at,
		last_error, created_at, last_run_at, user_agent
		FROM accounts ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Account
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func AccountsByOwner(ownerID string) ([]*Account, error) {
	rows, err := DB.Query(`SELECT `+accountCols+` FROM accounts WHERE owner_id = ? ORDER BY created_at DESC`, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Account
	for rows.Next() {
		a, err := scanAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func InsertAccount(a *Account) error {
	now := time.Now().UnixMilli()
	if a.CreatedAt == 0 {
		a.CreatedAt = now
	}
	if a.WarmupStartedAt == 0 {
		a.WarmupStartedAt = now
	}
	if a.Status == "" {
		a.Status = "active"
	}
	if a.HealthScore == 0 {
		a.HealthScore = 100
	}
	_, err := DB.Exec(`INSERT INTO accounts (
		phone, session_encrypted, proxy, proxy_assigned_at, proxy_assigned_by,
		owner_id, device_model, device_system, device_app_version, device_lang,
		device_assigned_at, warmup_started_at, created_at, user_agent, status, health_score
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.Phone, a.SessionEncrypted, a.Proxy, now, "",
		a.OwnerID, a.DeviceModel, a.DeviceSystem, a.DeviceAppVersion, a.DeviceLang,
		now, a.WarmupStartedAt, a.CreatedAt, a.UserAgent, a.Status, a.HealthScore,
	)
	return err
}

func CountAccounts() (int, error) {
	var c int
	err := DB.QueryRow(`SELECT COUNT(*) FROM accounts`).Scan(&c)
	return c, err
}

func CountByOwner(ownerID string) (int, error) {
	var c int
	err := DB.QueryRow(`SELECT COUNT(*) FROM accounts WHERE owner_id = ?`, ownerID).Scan(&c)
	return c, err
}

func DeleteAccount(phone string) error {
	_, err := DB.Exec(`DELETE FROM accounts WHERE phone = ?`, phone)
	return err
}

func UpdateAccountProxy(phone, proxy string) error {
	_, err := DB.Exec(`UPDATE accounts SET proxy = ?, proxy_assigned_at = ? WHERE phone = ?`,
		proxy, time.Now().UnixMilli(), phone)
	return err
}

func UpdateAccountDevice(phone, model, system, app, lang string) error {
	_, err := DB.Exec(`UPDATE accounts
		SET device_model = ?, device_system = ?, device_app_version = ?, device_lang = ?,
		    device_assigned_at = ?
		WHERE phone = ?`, model, system, app, lang, time.Now().UnixMilli(), phone)
	return err
}

func UpdateAccountBehavior(phone string, profileID int) error {
	_, err := DB.Exec(`UPDATE accounts SET behavior_profile_id = ?, behavior_assigned_at = ? WHERE phone = ?`,
		profileID, time.Now().UnixMilli(), phone)
	return err
}

func UpdateAccountSession(phone, session string) error {
	_, err := DB.Exec(`UPDATE accounts SET session_encrypted = ? WHERE phone = ?`, session, phone)
	return err
}

func MarkDead(phone string) error {
	_, err := DB.Exec(`UPDATE accounts SET status = 'dead' WHERE phone = ?`, phone)
	return err
}

func MarkActive(phone string) error {
	_, err := DB.Exec(`UPDATE accounts SET status = 'active' WHERE phone = ?`, phone)
	return err
}

// ═══════════════════════════════════════════════════════════
// Behavior profiles
// ═══════════════════════════════════════════════════════════

type BehaviorProfile struct {
	ID          int64
	Name        string
	ProfileJSON string
	IsWarmup    bool
	CreatedAt   int64
}

func InsertBehaviorProfile(name, profileJSON string, isWarmup bool) error {
	flag := 0
	if isWarmup {
		flag = 1
	}
	_, err := DB.Exec(`INSERT OR IGNORE INTO behavior_profiles (name, profile_json, is_warmup, created_at) VALUES (?, ?, ?, ?)`,
		name, profileJSON, flag, time.Now().UnixMilli())
	return err
}

func ListBehaviorProfiles() ([]*BehaviorProfile, error) {
	rows, err := DB.Query(`SELECT id, name, profile_json, is_warmup, created_at FROM behavior_profiles`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*BehaviorProfile
	for rows.Next() {
		var p BehaviorProfile
		var isWarmup int
		if err := rows.Scan(&p.ID, &p.Name, &p.ProfileJSON, &isWarmup, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.IsWarmup = isWarmup != 0
		out = append(out, &p)
	}
	return out, rows.Err()
}

func GetBehaviorProfile(id int64) (*BehaviorProfile, error) {
	var p BehaviorProfile
	var isWarmup int
	err := DB.QueryRow(`SELECT id, name, profile_json, is_warmup, created_at FROM behavior_profiles WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.ProfileJSON, &isWarmup, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.IsWarmup = isWarmup != 0
	return &p, nil
}
