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
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Field weights: any name match outranks any tag match, then come the category, keywords and description.
const (
	scoreFullName    = 1000
	scoreNameWord    = 100
	scoreNamePrefix  = 80
	scoreNamePart    = 60
	scoreTagWord     = 50
	scoreTagPrefix   = 40
	scoreCategory    = 30
	scoreKeyword     = 25
	scoreTagPart     = 20
	scoreDescription = 10
	scoreDescPart    = 5
)

// Dropped from queries so "chat with ai" does not demand a description containing "with".
var stopWords = map[string]bool{
	"a": true, "an": true, "and": true, "for": true, "in": true, "of": true, "on": true, "or": true, "the": true, "to": true, "with": true,
	// Every template is self-hosted, and "x alternative" is a search for x.
	"self": true, "hosted": true, "selfhosted": true, "alternative": true, "alternatives": true,
}

// searchDoc is a template's text split once at load.
type searchDoc struct {
	// names holds the handle and display name without separators, so "uptimekuma" finds Uptime Kuma.
	names                                                   []string
	nameWords, tagWords, categoryWords, keywords, descWords []string
}

func newSearchDoc(l Listing, keywords []string) searchDoc {
	return searchDoc{
		names:         []string{compact(l.Name), compact(l.DisplayName)},
		nameWords:     append(words(l.Name), words(l.DisplayName)...),
		tagWords:      words(strings.Join(l.Tags, " ")),
		categoryWords: words(l.Category),
		keywords:      words(strings.Join(keywords, " ")),
		descWords:     words(l.Description),
	}
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func compact(s string) string { return strings.Join(words(s), "") }

// scoreWord ranks one query word against the template; 0 means it does not match.
func (d *searchDoc) scoreWord(w string) int {
	hasPrefix := func(s string) bool { return strings.HasPrefix(s, w) }
	contains := func(s string) bool { return strings.Contains(s, w) }
	// Inside a word, two letters match almost anything: "ai" is in "container".
	long := len(w) >= 3
	switch {
	case slices.Contains(d.nameWords, w) || slices.Contains(d.names, w):
		return scoreNameWord
	case slices.ContainsFunc(d.nameWords, hasPrefix) || slices.ContainsFunc(d.names, hasPrefix):
		return scoreNamePrefix
	case long && slices.ContainsFunc(d.names, contains):
		return scoreNamePart
	case slices.Contains(d.tagWords, w):
		return scoreTagWord
	case slices.ContainsFunc(d.tagWords, hasPrefix):
		return scoreTagPrefix
	case slices.ContainsFunc(d.categoryWords, hasPrefix):
		return scoreCategory
	case slices.ContainsFunc(d.keywords, hasPrefix):
		return scoreKeyword
	case long && slices.ContainsFunc(d.tagWords, contains):
		return scoreTagPart
	case slices.ContainsFunc(d.descWords, hasPrefix):
		return scoreDescription
	case long && slices.ContainsFunc(d.descWords, contains):
		return scoreDescPart
	case slices.ContainsFunc(d.names, contains):
		return scoreDescPart
	}
	return 0
}

// scoreTypo is scoreWord for a misspelt word; descriptions are left out because their many words match by accident.
func (d *searchDoc) scoreTypo(w string) int {
	best := 0
	for _, f := range []struct {
		words []string
		score int
	}{{d.nameWords, scoreNamePart}, {d.names, scoreNamePart}, {d.tagWords, scoreTagPart}, {d.categoryWords, scoreTagPart}, {d.keywords, scoreTagPart}} {
		for _, candidate := range f.words {
			if n, ok := typos(w, candidate); ok {
				best = max(best, f.score/n)
			}
		}
	}
	return best
}

type searchQuery struct {
	words []string
	// typo marks the words no template contains.
	typo []bool
	full string
}

const (
	maxKeywords   = 12
	maxKeywordLen = 40
)

func checkKeywords(keywords []string) error {
	if len(keywords) > maxKeywords {
		return fmt.Errorf("keywords: %d listed, at most %d", len(keywords), maxKeywords)
	}
	for i, k := range keywords {
		if k == "" || len(k) > maxKeywordLen || k != strings.ToLower(strings.TrimSpace(k)) {
			return fmt.Errorf("keywords: %q must be lowercase and 1-%d characters", k, maxKeywordLen)
		}
		if slices.Contains(keywords[:i], k) {
			return fmt.Errorf("keywords: %q is listed twice", k)
		}
	}
	return nil
}

// parseQuery decides per word whether it is a typo, so a correct word never brings in near misses.
func (c *Catalog) parseQuery(q string) searchQuery {
	all := words(q)
	sq := searchQuery{words: slices.DeleteFunc(slices.Clone(all), func(w string) bool { return stopWords[w] }), full: strings.Join(all, "")}
	if len(sq.words) == 0 {
		sq.words = all
	}
	sq.typo = make([]bool, len(sq.words))
	for i, w := range sq.words {
		sq.typo[i] = !slices.ContainsFunc(c.search, func(d searchDoc) bool { return d.scoreWord(w) > 0 })
	}
	return sq
}

// score requires every word to match somewhere and adds up their weights.
func (q searchQuery) score(d *searchDoc) int {
	if slices.Contains(d.names, q.full) && q.full != "" {
		return scoreFullName
	}
	total := 0
	for i, w := range q.words {
		s := 0
		if q.typo[i] {
			s = d.scoreTypo(w)
		} else {
			s = d.scoreWord(w)
		}
		if s == 0 {
			return 0
		}
		total += s
	}
	return total
}

// typos counts the edits turning w into candidate or a prefix of it, since the query may still be being typed.
func typos(w, candidate string) (int, bool) {
	a, b := []rune(w), []rune(candidate)
	limit := 0
	switch {
	case len(a) >= 8:
		limit = 2
	case len(a) >= 4:
		limit = 1
	}
	// People rarely miss the first letter, and requiring it removes most accidental matches.
	if limit == 0 || len(b) == 0 || a[0] != b[0] || len(b) < len(a)-limit {
		return 0, false
	}
	var before []int
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		row := make([]int, len(b)+1)
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			row[j] = min(prev[j]+1, row[j-1]+1, prev[j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				row[j] = min(row[j], before[j-2]+1)
			}
		}
		before, prev = prev, row
	}
	n := max(slices.Min(prev), 1)
	return n, n <= limit
}
