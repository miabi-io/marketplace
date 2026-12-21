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
	"testing"
	"time"
)

func TestStatsOverlayAndPopularity(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	ts := c.Templates()
	low, high := ts[0].Name, ts[len(ts)-1].Name
	before := c.DocumentETag()
	c.SetStats(NewStats(time.Now(), map[string]TemplateStats{low: {Installs: 50, Active: 1}, high: {Installs: 10, Active: 9}}))

	if c.DocumentETag() == before || c.ETag() != before {
		t.Error("counts must change the catalog document ETag and leave the content ETag alone")
	}
	page := c.Search(Query{Sort: "popularity", IncludeDeprecated: true, PerPage: 100})
	if page.Items[0].Name != high || page.Items[1].Name != low {
		t.Fatalf("popularity order starts %s, %s", page.Items[0].Name, page.Items[1].Name)
	}
	if page.Items[0].Active != 9 || page.Items[0].Installs != 10 {
		t.Errorf("counts not applied: %+v", page.Items[0])
	}
}

func TestStatsVersionFollowsTheCounts(t *testing.T) {
	a := NewStats(time.Now(), map[string]TemplateStats{"a": {Installs: 1}})
	b := NewStats(time.Now().Add(time.Hour), map[string]TemplateStats{"a": {Installs: 1}})
	c := NewStats(time.Now(), map[string]TemplateStats{"a": {Installs: 2}})
	if a.version != b.version {
		t.Error("the same counts must keep the version, whenever they were computed")
	}
	if a.version == c.version {
		t.Error("changed counts must change the version")
	}
}
