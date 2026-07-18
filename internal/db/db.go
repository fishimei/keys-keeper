package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"keys_keeper/internal/model"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

func Open(path string) (*DB, error) {
	sqlDB, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	d := &DB{sqlDB}
	if err := d.migrate(); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return d, nil
}

func (d *DB) migrate() error {
	_, err := d.Exec(`
CREATE TABLE IF NOT EXISTS platforms (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL UNIQUE,
  note TEXT NOT NULL DEFAULT '',
  color TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS keys (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  platform_id INTEGER NOT NULL REFERENCES platforms(id) ON DELETE CASCADE,
  value TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'available',
  created_at TEXT NOT NULL,
  taken_at TEXT,
  take_batch_id INTEGER,
  UNIQUE(platform_id, value)
);
CREATE INDEX IF NOT EXISTS idx_keys_platform_status ON keys(platform_id, status, id);
CREATE TABLE IF NOT EXISTS take_batches (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  platform_id INTEGER NOT NULL REFERENCES platforms(id),
  count INTEGER NOT NULL,
  format TEXT NOT NULL,
  created_at TEXT NOT NULL,
  via TEXT NOT NULL DEFAULT 'web'
);
CREATE TABLE IF NOT EXISTS sessions (
  id TEXT PRIMARY KEY,
  expires_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS admin_settings (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  api_key_hash TEXT,
  api_key_prefix TEXT,
  api_key_created_at TEXT
);
INSERT OR IGNORE INTO admin_settings (id) VALUES (1);
`)
	return err
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

// --- sessions ---

func (d *DB) CreateSession(id string, expires time.Time) error {
	_, err := d.Exec(`INSERT INTO sessions(id, expires_at) VALUES(?, ?)`, id, expires.UTC().Format(time.RFC3339))
	return err
}

func (d *DB) ValidSession(id string) (bool, error) {
	var exp string
	err := d.QueryRow(`SELECT expires_at FROM sessions WHERE id = ?`, id).Scan(&exp)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	t, err := time.Parse(time.RFC3339, exp)
	if err != nil || time.Now().After(t) {
		_, _ = d.Exec(`DELETE FROM sessions WHERE id = ?`, id)
		return false, nil
	}
	return true, nil
}

func (d *DB) DeleteSession(id string) error {
	_, err := d.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	return err
}

func (d *DB) DeleteAllSessions() error {
	_, err := d.Exec(`DELETE FROM sessions`)
	return err
}

// --- admin api key ---

func (d *DB) GetAPIKeyMeta() (hash, prefix, created string, err error) {
	var h, p, c sql.NullString
	err = d.QueryRow(`SELECT api_key_hash, api_key_prefix, api_key_created_at FROM admin_settings WHERE id = 1`).
		Scan(&h, &p, &c)
	if err != nil {
		return
	}
	hash, prefix, created = h.String, p.String, c.String
	return
}

func (d *DB) SetAPIKey(hash, prefix string) (created string, err error) {
	created = now()
	_, err = d.Exec(`UPDATE admin_settings SET api_key_hash=?, api_key_prefix=?, api_key_created_at=? WHERE id=1`,
		hash, prefix, created)
	return
}

func (d *DB) ClearAPIKey() error {
	_, err := d.Exec(`UPDATE admin_settings SET api_key_hash=NULL, api_key_prefix=NULL, api_key_created_at=NULL WHERE id=1`)
	return err
}

// --- platforms ---

func (d *DB) ListPlatforms() ([]model.Platform, error) {
	rows, err := d.Query(`
SELECT p.id, p.name, p.note, p.color, p.created_at,
  COALESCE(SUM(CASE WHEN k.status='available' THEN 1 ELSE 0 END),0),
  COALESCE(SUM(CASE WHEN k.status='taken' THEN 1 ELSE 0 END),0),
  COALESCE(COUNT(k.id),0)
FROM platforms p
LEFT JOIN keys k ON k.platform_id = p.id
GROUP BY p.id
ORDER BY p.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Platform
	for rows.Next() {
		var p model.Platform
		if err := rows.Scan(&p.ID, &p.Name, &p.Note, &p.Color, &p.CreatedAt, &p.Available, &p.Taken, &p.Total); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if out == nil {
		out = []model.Platform{}
	}
	return out, rows.Err()
}

func (d *DB) CreatePlatform(name, note, color string) (*model.Platform, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name required")
	}
	res, err := d.Exec(`INSERT INTO platforms(name, note, color, created_at) VALUES(?,?,?,?)`, name, note, color, now())
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, fmt.Errorf("platform name already exists")
		}
		return nil, err
	}
	id, _ := res.LastInsertId()
	return d.GetPlatform(id)
}

func (d *DB) GetPlatform(id int64) (*model.Platform, error) {
	var p model.Platform
	err := d.QueryRow(`
SELECT p.id, p.name, p.note, p.color, p.created_at,
  COALESCE(SUM(CASE WHEN k.status='available' THEN 1 ELSE 0 END),0),
  COALESCE(SUM(CASE WHEN k.status='taken' THEN 1 ELSE 0 END),0),
  COALESCE(COUNT(k.id),0)
FROM platforms p
LEFT JOIN keys k ON k.platform_id = p.id
WHERE p.id = ?
GROUP BY p.id`, id).Scan(&p.ID, &p.Name, &p.Note, &p.Color, &p.CreatedAt, &p.Available, &p.Taken, &p.Total)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("platform not found")
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (d *DB) UpdatePlatform(id int64, name, note, color *string) (*model.Platform, error) {
	p, err := d.GetPlatform(id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		p.Name = strings.TrimSpace(*name)
		if p.Name == "" {
			return nil, fmt.Errorf("name required")
		}
	}
	if note != nil {
		p.Note = *note
	}
	if color != nil {
		p.Color = *color
	}
	_, err = d.Exec(`UPDATE platforms SET name=?, note=?, color=? WHERE id=?`, p.Name, p.Note, p.Color, id)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return nil, fmt.Errorf("platform name already exists")
		}
		return nil, err
	}
	return d.GetPlatform(id)
}

func (d *DB) DeletePlatform(id int64) error {
	var n int
	if err := d.QueryRow(`SELECT COUNT(*) FROM keys WHERE platform_id=?`, id).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("platform has keys; delete keys first or empty platform")
	}
	res, err := d.Exec(`DELETE FROM platforms WHERE id=?`, id)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return fmt.Errorf("platform not found")
	}
	return nil
}

// --- keys import / take ---

func (d *DB) ImportKeys(platformID int64, text string) (*model.ImportResult, error) {
	if _, err := d.GetPlatform(platformID); err != nil {
		return nil, err
	}
	lines := strings.Split(text, "\n")
	res := &model.ImportResult{}
	tx, err := d.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT INTO keys(platform_id, value, status, created_at) VALUES(?,?,'available',?)`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	seen := map[string]struct{}{}
	ts := now()
	for _, line := range lines {
		v := strings.TrimSpace(line)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			res.SkippedDuplicate++
			continue
		}
		seen[v] = struct{}{}
		_, err := stmt.Exec(platformID, v, ts)
		if err != nil {
			if strings.Contains(err.Error(), "UNIQUE") {
				res.SkippedDuplicate++
				continue
			}
			return nil, err
		}
		res.Added++
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return res, nil
}

func FormatKeys(keys []string, format string) string {
	switch format {
	case "csv", "comma":
		return strings.Join(keys, ",")
	case "json":
		// minimal json array without extra deps
		var b strings.Builder
		b.WriteByte('[')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteByte('"')
			b.WriteString(escapeJSON(k))
			b.WriteByte('"')
		}
		b.WriteByte(']')
		return b.String()
	default: // lines
		return strings.Join(keys, "\n")
	}
}

func escapeJSON(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case '\\', '"':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func (d *DB) TakeKeys(platformID int64, count int, format, via string) (*model.TakeResult, error) {
	if count <= 0 {
		return nil, fmt.Errorf("count must be > 0")
	}
	if format == "" {
		format = "lines"
	}
	if via == "" {
		via = "web"
	}
	tx, err := d.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
SELECT id, value FROM keys
WHERE platform_id=? AND status='available'
ORDER BY id ASC
LIMIT ?`, platformID, count)
	if err != nil {
		return nil, err
	}
	var ids []int64
	var keys []string
	for rows.Next() {
		var id int64
		var v string
		if err := rows.Scan(&id, &v); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
		keys = append(keys, v)
	}
	rows.Close()
	if len(keys) < count {
		return nil, fmt.Errorf("insufficient stock: need %d, have %d", count, len(keys))
	}

	res, err := tx.Exec(`INSERT INTO take_batches(platform_id, count, format, created_at, via) VALUES(?,?,?,?,?)`,
		platformID, count, format, now(), via)
	if err != nil {
		return nil, err
	}
	batchID, _ := res.LastInsertId()
	ts := now()
	for _, id := range ids {
		if _, err := tx.Exec(`UPDATE keys SET status='taken', taken_at=?, take_batch_id=? WHERE id=? AND status='available'`,
			ts, batchID, id); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &model.TakeResult{
		BatchID: batchID,
		Count:   count,
		Format:  format,
		Keys:    keys,
		Text:    FormatKeys(keys, format),
	}, nil
}

func (d *DB) Stats(lowThreshold int) (*model.Stats, error) {
	plats, err := d.ListPlatforms()
	if err != nil {
		return nil, err
	}
	s := &model.Stats{
		Platforms:         make([]model.PlatformStat, 0, len(plats)),
		LowStockThreshold: lowThreshold,
		LowStock:          []model.PlatformStat{},
	}
	for _, p := range plats {
		ps := model.PlatformStat{ID: p.ID, Name: p.Name, Available: p.Available, Taken: p.Taken, Total: p.Total, Color: p.Color}
		s.Platforms = append(s.Platforms, ps)
		if p.Available <= lowThreshold {
			s.LowStock = append(s.LowStock, ps)
		}
	}
	since := time.Now().UTC().Add(-7 * 24 * time.Hour).Format(time.RFC3339)
	_ = d.QueryRow(`SELECT COALESCE(SUM(count),0) FROM take_batches WHERE created_at >= ?`, since).Scan(&s.TakenLast7Days)
	return s, nil
}

func maskKey(v string) string {
	r := []rune(v)
	n := len(r)
	if n <= 8 {
		if n <= 2 {
			return strings.Repeat("*", n)
		}
		return string(r[:1]) + strings.Repeat("*", n-2) + string(r[n-1:])
	}
	return string(r[:4]) + strings.Repeat("*", n-8) + string(r[n-4:])
}

// ListTakeBatches returns recent consume logs, newest first.
func (d *DB) ListTakeBatches(limit int) ([]model.TakeBatch, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := d.Query(`
SELECT b.id, b.platform_id, COALESCE(p.name,''), b.count, b.format, b.via, b.created_at
FROM take_batches b
LEFT JOIN platforms p ON p.id = b.platform_id
ORDER BY b.id DESC
LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.TakeBatch{}
	for rows.Next() {
		var b model.TakeBatch
		if err := rows.Scan(&b.ID, &b.PlatformID, &b.PlatformName, &b.Count, &b.Format, &b.Via, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// GetTakeBatch returns one batch with masked key values.
func (d *DB) GetTakeBatch(id int64) (*model.TakeBatch, error) {
	var b model.TakeBatch
	err := d.QueryRow(`
SELECT b.id, b.platform_id, COALESCE(p.name,''), b.count, b.format, b.via, b.created_at
FROM take_batches b
LEFT JOIN platforms p ON p.id = b.platform_id
WHERE b.id = ?`, id).Scan(&b.ID, &b.PlatformID, &b.PlatformName, &b.Count, &b.Format, &b.Via, &b.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("batch not found")
	}
	if err != nil {
		return nil, err
	}
	rows, err := d.Query(`SELECT value FROM keys WHERE take_batch_id=? ORDER BY id ASC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	b.KeysMasked = []string{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		b.KeysMasked = append(b.KeysMasked, maskKey(v))
	}
	return &b, rows.Err()
}
