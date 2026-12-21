package db

import (
	"database/sql"
	"encoding/json"
	"time"
)

// ═══════════════════════════════════════════════════════════
// Users
// ═══════════════════════════════════════════════════════════

type User struct {
	ID           string
	Username     string
	FirstName    string
	LastName     string
	Role         string
	SessionQuota int
	AddedAt      int64
	AddedBy      string
	LastSeen     int64
}

func scanUser(s interface{ Scan(...any) error }) (*User, error) {
	var u User
	var username, first, last, addedBy sql.NullString
	var lastSeen sql.NullInt64
	err := s.Scan(&u.ID, &username, &first, &last, &u.Role, &u.SessionQuota, &u.AddedAt, &addedBy, &lastSeen)
	if err != nil {
		return nil, err
	}
	u.Username = username.String
	u.FirstName = first.String
	u.LastName = last.String
	u.AddedBy = addedBy.String
	u.LastSeen = lastSeen.Int64
	return &u, nil
}

const userCols = `id, username, first_name, last_name, role, session_quota, added_at, added_by, last_seen`

func GetUser(id string) (*User, error) {
	row := DB.QueryRow(`SELECT `+userCols+` FROM users WHERE id = ?`, id)
	u, err := scanUser(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return u, err
}

func InsertUser(id, username, firstName, lastName, role string, quota int, addedBy string) error {
	_, err := DB.Exec(`INSERT OR IGNORE INTO users
		(id, username, first_name, last_name, role, session_quota, added_at, added_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, username, firstName, lastName, role, quota, time.Now().UnixMilli(), addedBy)
	return err
}

func ListUsers() ([]*User, error) {
	rows, err := DB.Query(`SELECT ` + userCols + ` FROM users ORDER BY added_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func ListSuperAdmins() ([]*User, error) {
	rows, err := DB.Query(`SELECT ` + userCols + ` FROM users WHERE role = 'superadmin'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func ListAdmins() ([]*User, error) {
	rows, err := DB.Query(`SELECT ` + userCols + ` FROM users WHERE role IN ('superadmin','admin')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func UpdateUserRole(id, role string) error {
	_, err := DB.Exec(`UPDATE users SET role = ? WHERE id = ?`, role, id)
	return err
}

func UpdateUserQuota(id string, quota int) error {
	_, err := DB.Exec(`UPDATE users SET session_quota = ? WHERE id = ?`, quota, id)
	return err
}

func DeleteUser(id string) error {
	_, err := DB.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}

func TouchUser(id string) error {
	_, err := DB.Exec(`UPDATE users SET last_seen = ? WHERE id = ?`, time.Now().UnixMilli(), id)
	return err
}

// ═══════════════════════════════════════════════════════════
// Channels
// ═══════════════════════════════════════════════════════════

type Channel struct {
	ID      int64
	Name    string
	OwnerID string
	AddedAt int64
}

func ListChannels() ([]*Channel, error) {
	rows, err := DB.Query(`SELECT id, name, owner_id, added_at FROM channels ORDER BY added_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Channel
	for rows.Next() {
		var c Channel
		var owner sql.NullString
		if err := rows.Scan(&c.ID, &c.Name, &owner, &c.AddedAt); err != nil {
			return nil, err
		}
		c.OwnerID = owner.String
		out = append(out, &c)
	}
	return out, rows.Err()
}

func FindChannel(name string) (*Channel, error) {
	var c Channel
	var owner sql.NullString
	err := DB.QueryRow(`SELECT id, name, owner_id, added_at FROM channels WHERE name = ?`, name).
		Scan(&c.ID, &c.Name, &owner, &c.AddedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.OwnerID = owner.String
	return &c, nil
}

func InsertChannel(name, ownerID string) error {
	_, err := DB.Exec(`INSERT INTO channels (name, owner_id, added_at) VALUES (?, ?, ?)`,
		name, ownerID, time.Now().UnixMilli())
	return err
}

func DeleteChannel(name string) error {
	_, err := DB.Exec(`DELETE FROM channels WHERE name = ?`, name)
	return err
}

// ═══════════════════════════════════════════════════════════
// Runs
// ═══════════════════════════════════════════════════════════

type Run struct {
	ID          int64
	Type        string
	Mode        string
	ActorID     string
	Status      string
	TotalItems  int
	DoneItems   int
	FailedItems int
	StartedAt   int64
	FinishedAt  int64
	ResultJSON  string
	Error       string
}

func CreateRun(typ, mode, actorID string, total int) (int64, error) {
	res, err := DB.Exec(`INSERT INTO runs (type, mode, actor_id, status, total_items, started_at)
		VALUES (?, ?, ?, 'running', ?, ?)`, typ, mode, actorID, total, time.Now().UnixMilli())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func FinishRun(id int64, done, failed int, resultJSON string) error {
	_, err := DB.Exec(`UPDATE runs
		SET status = 'completed', done_items = ?, failed_items = ?, finished_at = ?, result_json = ?
		WHERE id = ?`, done, failed, time.Now().UnixMilli(), resultJSON, id)
	return err
}

func FailRun(id int64, errMsg string) error {
	_, err := DB.Exec(`UPDATE runs SET status = 'failed', error = ?, finished_at = ? WHERE id = ?`,
		errMsg, time.Now().UnixMilli(), id)
	return err
}

func StopRun(id int64) error {
	_, err := DB.Exec(`UPDATE runs SET status = 'stopped', finished_at = ? WHERE id = ?`,
		time.Now().UnixMilli(), id)
	return err
}

func UpdateRunTotal(id int64, total int) error {
	_, err := DB.Exec(`UPDATE runs SET total_items = ? WHERE id = ?`, total, id)
	return err
}

func scanRun(s interface{ Scan(...any) error }) (*Run, error) {
	var r Run
	var actor, resultJSON, errStr sql.NullString
	var startedAt, finishedAt sql.NullInt64
	err := s.Scan(&r.ID, &r.Type, &r.Mode, &actor, &r.Status,
		&r.TotalItems, &r.DoneItems, &r.FailedItems,
		&startedAt, &finishedAt, &resultJSON, &errStr)
	if err != nil {
		return nil, err
	}
	r.ActorID = actor.String
	r.StartedAt = startedAt.Int64
	r.FinishedAt = finishedAt.Int64
	r.ResultJSON = resultJSON.String
	r.Error = errStr.String
	return &r, nil
}

const runCols = `id, type, mode, actor_id, status, total_items, done_items, failed_items, started_at, finished_at, result_json, error`

func GetRun(id int64) (*Run, error) {
	row := DB.QueryRow(`SELECT `+runCols+` FROM runs WHERE id = ?`, id)
	r, err := scanRun(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return r, err
}

func ListRuns(limit int) ([]*Run, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := DB.Query(`SELECT `+runCols+` FROM runs ORDER BY started_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ═══════════════════════════════════════════════════════════
// Proxy latency
// ═══════════════════════════════════════════════════════════

type ProxyLatency struct {
	Proxy     string
	LatencyMs int
	IsDead    bool
	CheckedAt int64
}

func SetProxyLatency(proxy string, latency int, dead bool) error {
	flag := 0
	if dead {
		flag = 1
	}
	_, err := DB.Exec(`INSERT INTO proxy_latency (proxy, latency_ms, is_dead, checked_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(proxy) DO UPDATE SET
			latency_ms = excluded.latency_ms,
			is_dead = excluded.is_dead,
			checked_at = excluded.checked_at`,
		proxy, latency, flag, time.Now().UnixMilli())
	return err
}

func GetProxyLatency(proxy string) (*ProxyLatency, error) {
	var p ProxyLatency
	var dead int
	err := DB.QueryRow(`SELECT proxy, latency_ms, is_dead, checked_at FROM proxy_latency WHERE proxy = ?`, proxy).
		Scan(&p.Proxy, &p.LatencyMs, &dead, &p.CheckedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.IsDead = dead != 0
	return &p, nil
}

func ListDeadProxies() ([]string, error) {
	rows, err := DB.Query(`SELECT proxy FROM proxy_latency WHERE is_dead = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ═══════════════════════════════════════════════════════════
// Audit
// ═══════════════════════════════════════════════════════════

func Audit(action, actor string, meta map[string]any) error {
	if meta == nil {
		meta = map[string]any{}
	}
	data, _ := json.Marshal(meta)
	_, err := DB.Exec(`INSERT INTO audit_log (ts, action, actor, meta_json) VALUES (?, ?, ?, ?)`,
		time.Now().UnixMilli(), action, actor, string(data))
	return err
}

// RecentAudit — Node.js လိုမျိုး meta fields ကို flatten ပြန်ပေး
func RecentAudit(limit int) ([]map[string]any, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := DB.Query(`SELECT ts, action, actor, meta_json FROM audit_log ORDER BY ts DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []map[string]any
	for rows.Next() {
		var ts int64
		var action, actor string
		var metaJSON sql.NullString
		if err := rows.Scan(&ts, &action, &actor, &metaJSON); err != nil {
			return nil, err
		}
		entry := map[string]any{
			"ts":     ts,
			"action": action,
			"actor":  actor,
		}
		var meta map[string]any
		if metaJSON.String != "" && json.Unmarshal([]byte(metaJSON.String), &meta) == nil {
			for k, v := range meta {
				entry[k] = v
			}
		}
		out = append(out, entry)
	}
	return out, rows.Err()
}

// ═══════════════════════════════════════════════════════════
// Stats
// ═══════════════════════════════════════════════════════════

type StatsDelta struct {
	Joined    int
	Views     int
	Reactions int
	AdsViewed int
	Clicks    int
	AdsJoined int
	Shares    int
}

func UpdateStats(date, channel, owner string, d StatsDelta) error {
	_, err := DB.Exec(`INSERT INTO stats_daily
		(date, channel, owner_id, joined, views, reactions, ads_viewed, clicks, ads_joined, shares)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(date, channel, owner_id) DO UPDATE SET
			joined     = joined     + excluded.joined,
			views      = views      + excluded.views,
			reactions  = reactions  + excluded.reactions,
			ads_viewed = ads_viewed + excluded.ads_viewed,
			clicks     = clicks     + excluded.clicks,
			ads_joined = ads_joined + excluded.ads_joined,
			shares     = shares     + excluded.shares`,
		date, channel, owner,
		d.Joined, d.Views, d.Reactions,
		d.AdsViewed, d.Clicks, d.AdsJoined, d.Shares,
	)
	return err
}

func StatsAll() (*StatsDelta, error) {
	var d StatsDelta
	err := DB.QueryRow(`SELECT
		COALESCE(SUM(joined),0),
		COALESCE(SUM(views),0),
		COALESCE(SUM(reactions),0),
		COALESCE(SUM(ads_viewed),0),
		COALESCE(SUM(clicks),0),
		COALESCE(SUM(ads_joined),0),
		COALESCE(SUM(shares),0)
		FROM stats_daily`).Scan(&d.Joined, &d.Views, &d.Reactions, &d.AdsViewed, &d.Clicks, &d.AdsJoined, &d.Shares)
	return &d, err
}

func StatsByOwner(ownerID string) (*StatsDelta, error) {
	var d StatsDelta
	err := DB.QueryRow(`SELECT
		COALESCE(SUM(joined),0),
		COALESCE(SUM(views),0),
		COALESCE(SUM(reactions),0),
		COALESCE(SUM(ads_viewed),0),
		COALESCE(SUM(clicks),0),
		COALESCE(SUM(ads_joined),0),
		COALESCE(SUM(shares),0)
		FROM stats_daily WHERE owner_id = ?`, ownerID).
		Scan(&d.Joined, &d.Views, &d.Reactions, &d.AdsViewed, &d.Clicks, &d.AdsJoined, &d.Shares)
	return &d, err
}

type ChannelStats struct {
	Channel string
	StatsDelta
}

func StatsByChannel() ([]ChannelStats, error) {
	rows, err := DB.Query(`SELECT
		channel,
		SUM(joined), SUM(views), SUM(reactions),
		SUM(ads_viewed), SUM(clicks), SUM(ads_joined), SUM(shares)
		FROM stats_daily
		GROUP BY channel
		ORDER BY SUM(views) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChannelStats
	for rows.Next() {
		var c ChannelStats
		if err := rows.Scan(
			&c.Channel,
			&c.Joined, &c.Views, &c.Reactions,
			&c.AdsViewed, &c.Clicks, &c.AdsJoined, &c.Shares,
		); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
