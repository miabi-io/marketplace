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

package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

type TemplateStats struct {
	Installs int64 `json:"installs"`
	Active   int64 `json:"active"`
}

// Stats is the published install-count aggregate.
type Stats struct {
	GeneratedAt time.Time
	Templates   map[string]TemplateStats
	version     string
}

// NewStats versions the counts, so the document ETag moves only when a published number does.
func NewStats(generatedAt time.Time, templates map[string]TemplateStats) *Stats {
	data, _ := json.Marshal(templates)
	sum := sha256.Sum256(data)
	return &Stats{GeneratedAt: generatedAt, Templates: templates, version: hex.EncodeToString(sum[:8])}
}

func (c *Catalog) SetStats(s *Stats) { c.stats.Store(s) }

// Listing is the card view with live install counts; use it instead of Template.Listing outside the catalog build.
func (c *Catalog) Listing(t *Template) Listing {
	l := t.Listing()
	if s := c.stats.Load(); s != nil {
		if ts, ok := s.Templates[t.Name]; ok {
			l.Installs, l.Active = ts.Installs, ts.Active
		}
	}
	return l
}

// DocumentETag also changes with the counts, which /v1/export and /v1/index do not carry.
func (c *Catalog) DocumentETag() string {
	s := c.stats.Load()
	if s == nil {
		return c.etag
	}
	sum := sha256.Sum256([]byte(c.etag + s.version))
	return `"` + hex.EncodeToString(sum[:]) + `"`
}
