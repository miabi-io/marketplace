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
	"slices"
	"testing"
)

func searchNames(c *Catalog, q string) []string {
	var out []string
	for _, l := range c.Search(Query{Q: q, PerPage: 100}).Items {
		out = append(out, l.Name)
	}
	return out
}

func TestSearchRanksTheBestMatchFirst(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for q, want := range map[string]string{
		"postgres":             "postgresql",
		"PostgreSQL":           "postgresql",
		"redis":                "redis",
		"ai":                   "akili",
		"wiki":                 "wikijs",
		"wiki.js":              "wikijs",
		"uptimekuma":           "uptime-kuma",
		"uptime kuma":          "uptime-kuma",
		"next cloud":           "nextcloud",
		"git ci":               "gitlab",
		"postgress":            "postgresql",
		"nextclud":             "nextcloud",
		"wrodpress":            "wordpress",
		"grafna":               "grafana",
		"vaultwarden password": "vaultwarden",
		"mongdb":               "mongodb",
	} {
		if got := searchNames(c, q); len(got) == 0 || got[0] != want {
			t.Errorf("%q: got %v, want %s first", q, got, want)
		}
	}
}

func TestSearchStaysPrecise(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"zzzzqqq", "nginx zzzzqqq", "!!!", "xk"} {
		if got := searchNames(c, q); len(got) != 0 {
			t.Errorf("%q: got %v, want nothing", q, got)
		}
	}
	// A correctly spelt word must not bring in near misses.
	if got := searchNames(c, "gitea"); slices.Contains(got, "gitlab") {
		t.Errorf("gitea: got %v", got)
	}
	if a, b := searchNames(c, "wiki for the docs"), searchNames(c, "wiki docs"); !slices.Equal(a, b) {
		t.Errorf("filler words changed the results: %v vs %v", a, b)
	}
}

func TestKeywords(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for q, want := range map[string]string{
		"dropbox":              "nextcloud",
		"dropbox alternative":  "nextcloud",
		"slack":                "mattermost",
		"self hosted notion":   "outline",
		"zapier":               "n8n",
		"google analytics":     "matomo",
		"github":               "gitlab",
		"plex":                 "jellyfin",
		"1password":            "vaultwarden",
		"docusing alternative": "documenso",
	} {
		if got := searchNames(c, q); !slices.Contains(got, want) {
			t.Errorf("%q: got %v, want %s among them", q, got, want)
		}
	}
	for name, bad := range map[string][]string{
		"uppercase": {"Dropbox"}, "empty": {""}, "duplicate": {"a", "a"}, "many": make([]string, maxKeywords+1),
	} {
		if checkKeywords(bad) == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestExplicitSortOverridesRelevance(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	items := c.Search(Query{Q: "postgres", Sort: "updated", PerPage: 100}).Items
	if !slices.IsSortedFunc(items, func(a, b Listing) int {
		switch {
		case a.Updated > b.Updated:
			return -1
		case a.Updated < b.Updated:
			return 1
		}
		return 0
	}) {
		t.Error("sort=updated was not honoured for a search")
	}
}

func TestTypos(t *testing.T) {
	for _, tc := range []struct {
		word, candidate string
		want            bool
	}{
		{"nextclud", "nextcloud", true},
		{"wrodpress", "wordpress", true},
		{"grfa", "grafana", true},
		{"nextcluod", "nextcloud", true},
		{"rediz", "redis", true},
		{"red", "rad", false},
		{"kimai", "mimai", false},
		{"ghost", "gatus", false},
	} {
		if _, got := typos(tc.word, tc.candidate); got != tc.want {
			t.Errorf("typos(%q, %q) = %v, want %v", tc.word, tc.candidate, got, tc.want)
		}
	}
}

func BenchmarkSearch(b *testing.B) {
	c, err := Load()
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		c.Search(Query{Q: "postgress wiki"})
	}
}
