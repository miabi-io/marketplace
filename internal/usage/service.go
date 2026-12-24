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
	"errors"
	"fmt"
	"io"
	"regexp"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jkaninda/logger"
	"github.com/miabi-io/marketplace/internal/catalog"
)

const (
	ReportSchema = 1
	MaxBodyBytes = 64 << 10
	maxTemplates = 500
	maxCount     = 1_000_000
	retention    = 2 * 365 * 24 * time.Hour

	recordTimeout = 5 * time.Second
	jobTimeout    = 30 * time.Second
	retryInterval = 30 * time.Second
)

type TemplateCount struct {
	Name     string `json:"name"`
	Installs int64  `json:"installs"`
	Active   int64  `json:"active"`
}

// Report is what Miabi sends once a day; InstallationID is a one-way hash, never the Install ID.
type Report struct {
	Schema         int             `json:"schema"`
	InstallationID string          `json:"installation_id"`
	Templates      []TemplateCount `json:"templates"`
}

var (
	installationIDPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
	templateNamePattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
)

func (r Report) Validate() error {
	if r.Schema != ReportSchema {
		return fmt.Errorf("unsupported schema %d", r.Schema)
	}
	if !installationIDPattern.MatchString(r.InstallationID) {
		return errors.New("installation_id must be 64 lowercase hex characters")
	}
	if len(r.Templates) > maxTemplates {
		return fmt.Errorf("at most %d templates per report", maxTemplates)
	}
	seen := make(map[string]bool, len(r.Templates))
	for _, t := range r.Templates {
		if !templateNamePattern.MatchString(t.Name) {
			return fmt.Errorf("invalid template name %q", t.Name)
		}
		if seen[t.Name] {
			return fmt.Errorf("template %q is listed twice", t.Name)
		}
		seen[t.Name] = true
		if t.Installs < 0 || t.Active < 0 || t.Installs > maxCount || t.Active > maxCount {
			return fmt.Errorf("counts for %q must be between 0 and %d", t.Name, maxCount)
		}
	}
	return nil
}

var (
	// ErrRateLimited is returned to a client that reports more often than any real installation would.
	ErrRateLimited   = errors.New("too many reports from this address")
	ErrInvalidReport = errors.New("invalid report")
)

type Service struct {
	store    *Store
	limits   Limits
	limiter  *limiter
	accepted atomic.Int64
	rejected atomic.Int64
	limited  atomic.Int64
	heldBack atomic.Int64
	dbUp     atomic.Bool
}

func NewService(store *Store) *Service {
	return &Service{store: store, limits: DefaultLimits, limiter: newLimiter(30, time.Hour)}
}

// Accept checks and stores one report; client is only used for rate limiting and never stored.
func (s *Service) Accept(ctx context.Context, client string, r Report) error {
	if !s.limiter.allow(client) {
		s.limited.Add(1)
		return ErrRateLimited
	}
	if err := r.Validate(); err != nil {
		s.rejected.Add(1)
		return fmt.Errorf("%w: %v", ErrInvalidReport, err)
	}
	err := s.record(ctx, r)
	// A client that hung up says nothing about the database.
	if ctx.Err() == nil {
		s.dbUp.Store(err == nil)
	}
	if err != nil {
		return err
	}
	s.accepted.Add(1)
	return nil
}

func (s *Service) record(ctx context.Context, r Report) error {
	ctx, cancel := context.WithTimeout(ctx, recordTimeout)
	defer cancel()
	if err := s.store.Migrate(ctx); err != nil {
		return err
	}
	return s.store.Record(ctx, r)
}

// Run publishes the counts into cat every interval and prunes once a day until ctx ends.
func (s *Service) Run(ctx context.Context, cat *catalog.Catalog, interval time.Duration) {
	lastPrune := ""
	for {
		wait := interval
		if err := s.publish(ctx, cat); err != nil {
			if ctx.Err() != nil {
				return
			}
			// The catalog keeps the last counts it was given.
			logger.Warn("install counts not refreshed", "error", err, "retry_in", retryInterval)
			wait = min(interval, retryInterval)
		} else if day := time.Now().UTC().Format(time.DateOnly); day != lastPrune && s.prune(ctx) {
			lastPrune = day
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

func (s *Service) publish(ctx context.Context, cat *catalog.Catalog) (err error) {
	ctx, cancel := context.WithTimeout(ctx, jobTimeout)
	defer cancel()
	defer func() { s.dbUp.Store(err == nil) }()

	if err := s.store.Migrate(ctx); err != nil {
		return err
	}
	stats, err := s.store.Aggregate(ctx, s.limits)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	cat.SetStats(catalog.NewStats(now, stats))
	n, err := s.store.HeldBack(ctx, s.limits)
	if err != nil {
		return err
	}
	s.heldBack.Store(n)
	installations, err := s.store.Installations(ctx, s.limits)
	if err != nil {
		return err
	}
	return s.store.SaveDay(ctx, now.Format(time.DateOnly), stats, installations)
}

func (s *Service) prune(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, jobTimeout)
	defer cancel()
	n, err := s.store.Prune(ctx, time.Now().Add(-retention))
	if err != nil {
		logger.Warn("usage prune failed", "error", err)
		return false
	}
	if n > 0 {
		logger.Info("forgot silent installations", "count", n)
	}
	return true
}

func (s *Service) WriteMetrics(w io.Writer) {
	fmt.Fprint(w, "# HELP marketplace_usage_reports_total Template usage reports by outcome.\n")
	fmt.Fprint(w, "# TYPE marketplace_usage_reports_total counter\n")
	fmt.Fprintf(w, "marketplace_usage_reports_total{outcome=\"accepted\"} %d\n", s.accepted.Load())
	fmt.Fprintf(w, "marketplace_usage_reports_total{outcome=\"rejected\"} %d\n", s.rejected.Load())
	fmt.Fprintf(w, "marketplace_usage_reports_total{outcome=\"rate_limited\"} %d\n", s.limited.Load())
	up := 0
	if s.dbUp.Load() {
		up = 1
	}
	fmt.Fprint(w, "# HELP marketplace_usage_database_up Whether the last use of the usage database succeeded.\n")
	fmt.Fprint(w, "# TYPE marketplace_usage_database_up gauge\n")
	fmt.Fprintf(w, "marketplace_usage_database_up %d\n", up)
	fmt.Fprint(w, "# HELP marketplace_usage_installations_held_back Installations not counted yet: seen on too few days.\n")
	fmt.Fprint(w, "# TYPE marketplace_usage_installations_held_back gauge\n")
	fmt.Fprintf(w, "marketplace_usage_installations_held_back %d\n", s.heldBack.Load())
}

// limiter is a fixed-window counter per client, held in memory only so no address is ever stored.
type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string]*window
	now    func() time.Time
}

type window struct {
	start time.Time
	n     int
}

func newLimiter(max int, w time.Duration) *limiter {
	return &limiter{max: max, window: w, hits: map[string]*window{}, now: time.Now}
}

func (l *limiter) allow(client string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.hits) > 50_000 {
		for k, w := range l.hits {
			if now.Sub(w.start) >= l.window {
				delete(l.hits, k)
			}
		}
	}
	w, ok := l.hits[client]
	if !ok || now.Sub(w.start) >= l.window {
		l.hits[client] = &window{start: now, n: 1}
		return true
	}
	if w.n >= l.max {
		return false
	}
	w.n++
	return true
}
