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
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miabi-io/marketplace/internal/catalog"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func newStore(t *testing.T) (*Store, *clock) {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "usage.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	c := &clock{t: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)}
	s.now = c.now
	return s, c
}

func id(n int) string { return fmt.Sprintf("%064x", n) }

func report(n int, counts ...TemplateCount) Report {
	return Report{Schema: ReportSchema, InstallationID: id(n), Templates: counts}
}

func record(t *testing.T, s *Store, r Report) {
	t.Helper()
	if err := s.Record(context.Background(), r); err != nil {
		t.Fatal(err)
	}
}

// everyone reports today and tomorrow, so each installation is seen on two days.
func twoDays(t *testing.T, s *Store, c *clock, reports ...Report) {
	t.Helper()
	for _, r := range reports {
		record(t, s, r)
	}
	c.t = c.t.Add(24 * time.Hour)
	for _, r := range reports {
		record(t, s, r)
	}
}

func TestPublishesOnlyEstablishedTemplates(t *testing.T) {
	s, c := newStore(t)
	ctx := context.Background()
	twoDays(t, s, c,
		report(1, TemplateCount{Name: "ghost", Installs: 2, Active: 1}, TemplateCount{Name: "rare", Installs: 1, Active: 1}),
		report(2, TemplateCount{Name: "ghost", Installs: 3, Active: 2}, TemplateCount{Name: "rare", Installs: 1, Active: 1}),
		report(3, TemplateCount{Name: "ghost", Installs: 1, Active: 1}),
	)
	record(t, s, report(4, TemplateCount{Name: "rare", Installs: 1, Active: 1}))

	got, err := s.Aggregate(ctx, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	if g := got["ghost"]; g.Installs != 6 || g.Active != 4 {
		t.Errorf("ghost = %+v, want 6 installs, 4 active", g)
	}
	if _, ok := got["rare"]; ok {
		t.Error("rare has three reporters but one was seen on a single day, so it must stay unpublished")
	}
	if n, _ := s.HeldBack(ctx, DefaultLimits); n != 1 {
		t.Errorf("held back = %d, want 1", n)
	}
}

func TestOneInstallationCannotDominate(t *testing.T) {
	s, c := newStore(t)
	twoDays(t, s, c,
		report(1, TemplateCount{Name: "n8n", Installs: 1_000_000, Active: 1_000_000}),
		report(2, TemplateCount{Name: "n8n", Installs: 1, Active: 1}),
		report(3, TemplateCount{Name: "n8n", Installs: 1, Active: 1}),
	)
	got, _ := s.Aggregate(context.Background(), DefaultLimits)
	if g := got["n8n"]; g.Installs != DefaultLimits.MaxInstalls+2 || g.Active != DefaultLimits.MaxActive+2 {
		t.Errorf("n8n = %+v, want each installation capped", g)
	}
}

func TestDroppedTemplateKeepsInstallsAndStaleInstallationsLoseActive(t *testing.T) {
	s, c := newStore(t)
	ctx := context.Background()
	twoDays(t, s, c,
		report(1, TemplateCount{Name: "wp", Installs: 4, Active: 3}),
		report(2, TemplateCount{Name: "wp", Installs: 1, Active: 1}),
		report(3, TemplateCount{Name: "wp", Installs: 1, Active: 1}),
	)
	record(t, s, report(1))
	got, _ := s.Aggregate(ctx, DefaultLimits)
	if g := got["wp"]; g.Installs != 6 || g.Active != 2 {
		t.Errorf("after installation 1 drops wp: %+v, want 6 installs, 2 active", g)
	}

	c.t = c.t.Add(8 * 24 * time.Hour)
	record(t, s, report(2, TemplateCount{Name: "wp", Installs: 1, Active: 1}))
	got, _ = s.Aggregate(ctx, DefaultLimits)
	if g := got["wp"]; g.Active != 1 {
		t.Errorf("installations silent for over a week must not count as active: %+v", g)
	}
}

func TestPruneBackupAndDaily(t *testing.T) {
	s, c := newStore(t)
	ctx := context.Background()
	record(t, s, report(1, TemplateCount{Name: "a", Installs: 1}))
	c.t = c.t.Add(time.Hour)
	record(t, s, report(2, TemplateCount{Name: "a", Installs: 1}))
	if n, err := s.Prune(ctx, c.t.Add(-time.Minute)); err != nil || n != 1 {
		t.Fatalf("prune = %d, %v; want 1", n, err)
	}
	var reports int
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM reports`).Scan(&reports)
	if reports != 1 {
		t.Errorf("reports left = %d, want the pruned installation's gone", reports)
	}

	if err := s.SaveDay(ctx, "2026-12-01", map[string]catalog.TemplateStats{"a": {Installs: 5, Active: 2}}, map[string]int64{"a": 3}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDay(ctx, "2026-12-01", map[string]catalog.TemplateStats{"a": {Installs: 6, Active: 2}}, nil); err != nil {
		t.Fatal(err)
	}
	var installs int64
	_ = s.db.QueryRow(`SELECT installs FROM daily WHERE day = '2026-12-01' AND name = 'a'`).Scan(&installs)
	if installs != 6 {
		t.Errorf("daily row = %d, want the day's last count", installs)
	}

	bak := filepath.Join(t.TempDir(), "usage.db.bak")
	for range 2 {
		if err := s.Backup(ctx, bak); err != nil {
			t.Fatal(err)
		}
	}
	copyStore, err := Open(bak)
	if err != nil {
		t.Fatal(err)
	}
	defer copyStore.Close()
	_ = copyStore.db.QueryRow(`SELECT COUNT(*) FROM reports`).Scan(&reports)
	if reports != 1 {
		t.Errorf("backup holds %d reports, want 1", reports)
	}
	if _, err := os.Stat(bak + ".tmp"); !os.IsNotExist(err) {
		t.Error("backup left its temp file behind")
	}
}

func TestValidate(t *testing.T) {
	ok := report(1, TemplateCount{Name: "ghost", Installs: 1})
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	bad := map[string]Report{
		"schema":    {Schema: 2, InstallationID: id(1)},
		"id":        {Schema: 1, InstallationID: "abc"},
		"upper id":  {Schema: 1, InstallationID: strings.ToUpper(id(10))},
		"name":      report(1, TemplateCount{Name: "Ghost"}),
		"duplicate": report(1, TemplateCount{Name: "a"}, TemplateCount{Name: "a"}),
		"negative":  report(1, TemplateCount{Name: "a", Active: -1}),
		"huge":      report(1, TemplateCount{Name: "a", Installs: maxCount + 1}),
		"many":      {Schema: 1, InstallationID: id(1), Templates: make([]TemplateCount, maxTemplates+1)},
	}
	for name, r := range bad {
		if r.Validate() == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestAcceptRateLimitsPerClient(t *testing.T) {
	s, _ := newStore(t)
	svc := NewService(s, "")
	svc.limiter = newLimiter(2, time.Hour)
	ctx := context.Background()
	for i := range 2 {
		if err := svc.Accept(ctx, "203.0.113.1", report(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.Accept(ctx, "203.0.113.1", report(3)); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("third report = %v, want rate limited", err)
	}
	if err := svc.Accept(ctx, "203.0.113.2", report(3)); err != nil {
		t.Fatalf("another client must not share the limit: %v", err)
	}
	if err := svc.Accept(ctx, "203.0.113.3", Report{Schema: 9}); !errors.Is(err, ErrInvalidReport) {
		t.Fatalf("bad report = %v, want ErrInvalidReport", err)
	}
}
