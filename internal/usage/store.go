/*
 * Copyright 2026 Jonas Kaninda
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 */

package usage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/miabi-io/marketplace/internal/catalog"
	_ "modernc.org/sqlite"
)

const schemaVersion = 1

const schema = `
CREATE TABLE IF NOT EXISTS installations (
	id         TEXT PRIMARY KEY,
	first_seen INTEGER NOT NULL,
	last_seen  INTEGER NOT NULL,
	last_day   TEXT    NOT NULL,
	days_seen  INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS reports (
	installation_id TEXT    NOT NULL,
	name            TEXT    NOT NULL,
	installs        INTEGER NOT NULL,
	active          INTEGER NOT NULL,
	reported_at     INTEGER NOT NULL,
	PRIMARY KEY (installation_id, name)
);
CREATE INDEX IF NOT EXISTS reports_name ON reports (name);
CREATE TABLE IF NOT EXISTS daily (
	day           TEXT    NOT NULL,
	name          TEXT    NOT NULL,
	installs      INTEGER NOT NULL,
	active        INTEGER NOT NULL,
	installations INTEGER NOT NULL,
	PRIMARY KEY (day, name)
);
`

// Limits holds the publication rules; they apply when counting, so stored reports stay raw and the rules can change.
type Limits struct {
	MinInstallations int
	MinDaysSeen      int
	ActiveWindow     time.Duration
	MaxActive        int64
	MaxInstalls      int64
}

var DefaultLimits = Limits{
	MinInstallations: 3,
	MinDaysSeen:      2,
	ActiveWindow:     7 * 24 * time.Hour,
	MaxActive:        50,
	MaxInstalls:      200,
}

type Store struct {
	db  *sql.DB
	now func() time.Time
}

func Open(path string) (*Store, error) {
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite allows one writer; a single connection serialises writes instead of failing them with SQLITE_BUSY.
	db.SetMaxOpenConns(1)
	s := &Store{db: db, now: time.Now}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open usage database %s: %w", path, err)
	}
	return s, nil
}

func (s *Store) migrate() error {
	var v int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if v > schemaVersion {
		return fmt.Errorf("database schema %d is newer than this build (%d)", v, schemaVersion)
	}
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	_, err := s.db.Exec(fmt.Sprintf("PRAGMA user_version = %d", schemaVersion))
	return err
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// Record replaces an installation's report; a template it no longer lists keeps its installs but loses its active count.
func (s *Store) Record(ctx context.Context, r Report) error {
	now := s.now().UTC()
	day := now.Format(time.DateOnly)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
INSERT INTO installations (id, first_seen, last_seen, last_day, days_seen) VALUES (?, ?, ?, ?, 1)
ON CONFLICT (id) DO UPDATE SET
	last_seen = excluded.last_seen,
	days_seen = installations.days_seen + (installations.last_day <> excluded.last_day),
	last_day  = excluded.last_day`,
		r.InstallationID, now.Unix(), now.Unix(), day); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE reports SET active = 0, reported_at = ? WHERE installation_id = ?`,
		now.Unix(), r.InstallationID); err != nil {
		return err
	}
	for _, t := range r.Templates {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO reports (installation_id, name, installs, active, reported_at) VALUES (?, ?, ?, ?, ?)
ON CONFLICT (installation_id, name) DO UPDATE SET
	installs = excluded.installs, active = excluded.active, reported_at = excluded.reported_at`,
			r.InstallationID, t.Name, t.Installs, t.Active, now.Unix()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Aggregate is what the storefront publishes: only templates enough established installations report, each capped.
func (s *Store) Aggregate(ctx context.Context, l Limits) (map[string]catalog.TemplateStats, error) {
	since := s.now().Add(-l.ActiveWindow).Unix()
	rows, err := s.db.QueryContext(ctx, `
SELECT r.name,
       SUM(MIN(r.installs, ?)),
       SUM(CASE WHEN i.last_seen >= ? THEN MIN(r.active, ?) ELSE 0 END)
FROM reports r JOIN installations i ON i.id = r.installation_id
WHERE i.days_seen >= ? AND (r.installs > 0 OR r.active > 0)
GROUP BY r.name
HAVING COUNT(*) >= ?`,
		l.MaxInstalls, since, l.MaxActive, l.MinDaysSeen, l.MinInstallations)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]catalog.TemplateStats{}
	for rows.Next() {
		var name string
		var ts catalog.TemplateStats
		if err := rows.Scan(&name, &ts.Installs, &ts.Active); err != nil {
			return nil, err
		}
		out[name] = ts
	}
	return out, rows.Err()
}

// HeldBack counts installations that reported but are not counted yet, because they were seen on too few days.
func (s *Store) HeldBack(ctx context.Context, l Limits) (int64, error) {
	var n int64
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM installations WHERE days_seen < ?`, l.MinDaysSeen).Scan(&n)
	return n, err
}

// SaveDay overwrites today's row per template, so the last count of the day is the one kept.
func (s *Store) SaveDay(ctx context.Context, day string, stats map[string]catalog.TemplateStats, installations map[string]int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM daily WHERE day = ?`, day); err != nil {
		return err
	}
	for name, ts := range stats {
		if _, err := tx.ExecContext(ctx, `INSERT INTO daily (day, name, installs, active, installations) VALUES (?, ?, ?, ?, ?)`,
			day, name, ts.Installs, ts.Active, installations[name]); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Installations counts the installations behind each published template, for the daily history.
func (s *Store) Installations(ctx context.Context, l Limits) (map[string]int64, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT r.name, COUNT(*)
FROM reports r JOIN installations i ON i.id = r.installation_id
WHERE i.days_seen >= ? AND (r.installs > 0 OR r.active > 0)
GROUP BY r.name`, l.MinDaysSeen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var name string
		var n int64
		if err := rows.Scan(&name, &n); err != nil {
			return nil, err
		}
		out[name] = n
	}
	return out, rows.Err()
}

// Prune forgets installations silent since before, with their reports.
func (s *Store) Prune(ctx context.Context, before time.Time) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM reports WHERE installation_id IN (SELECT id FROM installations WHERE last_seen < ?)`, before.Unix()); err != nil {
		return 0, err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM installations WHERE last_seen < ?`, before.Unix())
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return n, tx.Commit()
}

// Backup writes a consistent copy to path; VACUUM INTO refuses an existing file, so it goes through a temp name.
func (s *Store) Backup(ctx context.Context, path string) error {
	tmp := path + ".tmp"
	_ = os.Remove(tmp)
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO '`+strings.ReplaceAll(tmp, "'", "''")+`'`); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
