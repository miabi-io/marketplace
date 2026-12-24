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
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/miabi-io/marketplace/internal/catalog"
)

const schema = `
CREATE TABLE IF NOT EXISTS installations (
	id         TEXT PRIMARY KEY,
	first_seen TIMESTAMPTZ NOT NULL,
	last_seen  TIMESTAMPTZ NOT NULL,
	last_day   DATE        NOT NULL,
	days_seen  INTEGER     NOT NULL
);
CREATE INDEX IF NOT EXISTS installations_last_seen ON installations (last_seen);
CREATE TABLE IF NOT EXISTS reports (
	installation_id TEXT        NOT NULL REFERENCES installations (id) ON DELETE CASCADE,
	name            TEXT        NOT NULL,
	installs        BIGINT      NOT NULL,
	active          BIGINT      NOT NULL,
	reported_at     TIMESTAMPTZ NOT NULL,
	PRIMARY KEY (installation_id, name)
);
CREATE TABLE IF NOT EXISTS daily (
	day           DATE   NOT NULL,
	name          TEXT   NOT NULL,
	installs      BIGINT NOT NULL,
	active        BIGINT NOT NULL,
	installations BIGINT NOT NULL,
	PRIMARY KEY (day, name)
);
`

// Advisory lock keys, shared by every replica on the same database.
const (
	lockMigrate int64 = 0x6d6b7401
	lockDaily   int64 = 0x6d6b7402
)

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
	pool *pgxpool.Pool
	now  func() time.Time

	mu       sync.Mutex
	migrated bool
}

// Open only checks the URL: it connects on first use, so the storefront starts while the database is down.
func Open(ctx context.Context, url string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("usage database URL: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("usage database: %w", err)
	}
	return &Store{pool: pool, now: time.Now}, nil
}

// Migrate creates the tables, once per process; every caller may retry it until the database answers.
func (s *Store) Migrate(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.migrated {
		return nil
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Concurrent CREATE TABLE IF NOT EXISTS can still collide when replicas start together.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, lockMigrate); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, schema)
		return err
	})
	s.migrated = err == nil
	return err
}

func (s *Store) Close() { s.pool.Close() }

// Record replaces an installation's report; a template it no longer lists keeps its installs but loses its active count.
func (s *Store) Record(ctx context.Context, r Report) error {
	now := s.now().UTC()
	names := make([]string, len(r.Templates))
	installs := make([]int64, len(r.Templates))
	active := make([]int64, len(r.Templates))
	for i, t := range r.Templates {
		names[i], installs[i], active[i] = t.Name, t.Installs, t.Active
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// First, so its row lock serialises two reports from the same installation.
		if _, err := tx.Exec(ctx, `
INSERT INTO installations (id, first_seen, last_seen, last_day, days_seen) VALUES ($1, $2, $2, $3::date, 1)
ON CONFLICT (id) DO UPDATE SET
	last_seen = excluded.last_seen,
	days_seen = installations.days_seen + (installations.last_day <> excluded.last_day)::int,
	last_day  = excluded.last_day`,
			r.InstallationID, now, now.Format(time.DateOnly)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE reports SET active = 0, reported_at = $2 WHERE installation_id = $1`,
			r.InstallationID, now); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
INSERT INTO reports (installation_id, name, installs, active, reported_at)
SELECT $1, t.name, t.installs, t.active, $2
FROM unnest($3::text[], $4::bigint[], $5::bigint[]) AS t (name, installs, active)
ON CONFLICT (installation_id, name) DO UPDATE SET
	installs = excluded.installs, active = excluded.active, reported_at = excluded.reported_at`,
			r.InstallationID, now, names, installs, active)
		return err
	})
}

// Aggregate is what the storefront publishes: only templates enough established installations report, each capped.
func (s *Store) Aggregate(ctx context.Context, l Limits) (map[string]catalog.TemplateStats, error) {
	rows, err := s.pool.Query(ctx, `
SELECT r.name,
       SUM(LEAST(r.installs, $1))::bigint,
       SUM(CASE WHEN i.last_seen >= $2 THEN LEAST(r.active, $3) ELSE 0 END)::bigint
FROM reports r JOIN installations i ON i.id = r.installation_id
WHERE i.days_seen >= $4 AND (r.installs > 0 OR r.active > 0)
GROUP BY r.name
HAVING COUNT(*) >= $5`,
		l.MaxInstalls, s.now().Add(-l.ActiveWindow), l.MaxActive, l.MinDaysSeen, l.MinInstallations)
	if err != nil {
		return nil, err
	}
	out := map[string]catalog.TemplateStats{}
	var name string
	var ts catalog.TemplateStats
	_, err = pgx.ForEachRow(rows, []any{&name, &ts.Installs, &ts.Active}, func() error {
		out[name] = ts
		return nil
	})
	return out, err
}

// HeldBack counts installations that reported but are not counted yet, because they were seen on too few days.
func (s *Store) HeldBack(ctx context.Context, l Limits) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM installations WHERE days_seen < $1`, l.MinDaysSeen).Scan(&n)
	return n, err
}

// SaveDay overwrites today's rows, so the day's last count is kept; it skips when another replica is writing them.
func (s *Store) SaveDay(ctx context.Context, day string, stats map[string]catalog.TemplateStats, installations map[string]int64) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var locked bool
		if err := tx.QueryRow(ctx, `SELECT pg_try_advisory_xact_lock($1)`, lockDaily).Scan(&locked); err != nil || !locked {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM daily WHERE day = $1::date`, day); err != nil {
			return err
		}
		batch := &pgx.Batch{}
		for name, ts := range stats {
			batch.Queue(`INSERT INTO daily (day, name, installs, active, installations) VALUES ($1::date, $2, $3, $4, $5)`,
				day, name, ts.Installs, ts.Active, installations[name])
		}
		return tx.SendBatch(ctx, batch).Close()
	})
}

// Installations counts the installations behind each published template, for the daily history.
func (s *Store) Installations(ctx context.Context, l Limits) (map[string]int64, error) {
	rows, err := s.pool.Query(ctx, `
SELECT r.name, COUNT(*)
FROM reports r JOIN installations i ON i.id = r.installation_id
WHERE i.days_seen >= $1 AND (r.installs > 0 OR r.active > 0)
GROUP BY r.name`, l.MinDaysSeen)
	if err != nil {
		return nil, err
	}
	out := map[string]int64{}
	var name string
	var n int64
	_, err = pgx.ForEachRow(rows, []any{&name, &n}, func() error {
		out[name] = n
		return nil
	})
	return out, err
}

// Prune forgets installations silent since before; their reports go with them.
func (s *Store) Prune(ctx context.Context, before time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM installations WHERE last_seen < $1`, before)
	return tag.RowsAffected(), err
}
