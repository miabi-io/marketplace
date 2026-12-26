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

package manifest

import (
	"regexp"
	"sort"
)

// Same syntax as the config and secret resolvers, which expand these at deploy time.
var refRe = regexp.MustCompile(`\$\{\{\s*(secrets|env)\.([A-Za-z0-9_.\-]+)\s*\}\}`)

// Mirrors the secret service's name rule, so a chosen name always resolves.
var secretNameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,62}$`)

func ValidSecretName(name string) bool { return secretNameRe.MatchString(name) }

func refsOf(s, kind string) []string {
	var out []string
	for _, m := range refRe.FindAllStringSubmatch(s, -1) {
		if m[1] == kind {
			out = append(out, m[2])
		}
	}
	return out
}

// SecretRefs lists the workspace secrets the template names literally, sorted and unique.
func (m *Manifest) SecretRefs() []string {
	seen := map[string]bool{}
	add := func(values map[string]string) {
		for _, v := range values {
			for _, n := range refsOf(v, "secrets") {
				seen[n] = true
			}
		}
	}
	if m.Stack != nil {
		add(m.Stack.Env)
	}
	for _, a := range m.Applications {
		add(a.Env)
	}
	for _, j := range m.Jobs {
		add(j.Env)
	}
	for _, c := range m.Configs {
		add(c.Files)
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
