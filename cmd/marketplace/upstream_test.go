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

package main

import (
	"strings"
	"testing"

	"github.com/miabi-io/marketplace/internal/catalog"
	"github.com/miabi-io/marketplace/manifest"
)

const twoApps = `apiVersion: miabi.io/v1
kind: Template
metadata:
  name: demo
  displayName: Demo
  version: 1.2.0 # keep me
databases:
  - name: db
    engine: postgres
    version: "17-alpine"
applications:
  - name: server
    primary: true
    image: jkaninda/posta
    # pinned for the demo
    tag: "0.15.0"
    ports:
      - container: 8080
    env:
      TAG: "not-a-tag-line"
  - name: worker
    image: jkaninda/posta
    tag: 0.15.1
inputs:
  - key: url
    type: string
routes:
  - app: server
    host: "{{ .inputs.url }}"
`

func TestRetagKeepsLayoutAndOnlyTouchesTargets(t *testing.T) {
	m, err := manifest.Parse([]byte(twoApps))
	if err != nil {
		t.Fatal(err)
	}
	out, changes, err := retag(twoApps, m, map[string]string{"worker": "0.19.0"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `    tag: "0.15.0"`) || !strings.Contains(out, `    tag: "0.19.0"`) {
		t.Fatalf("worker not retagged or server touched:\n%s", out)
	}
	if !strings.Contains(out, "# pinned for the demo") || !strings.Contains(out, `version: "17-alpine"`) {
		t.Fatalf("comments or database version lost:\n%s", out)
	}
	if len(changes) != 1 || !strings.Contains(changes[0], "0.15.1 → 0.19.0") {
		t.Fatalf("changes = %v", changes)
	}

	out, err = setManifestVersion(out, "1.2.0", "1.3.0")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "  version: 1.3.0 # keep me") {
		t.Fatalf("version not set:\n%s", out)
	}
	if _, err := manifest.Parse([]byte(out)); err != nil {
		t.Fatalf("result does not parse: %v", err)
	}
}

func TestRetagUnknownAppFails(t *testing.T) {
	m, err := manifest.Parse([]byte(twoApps))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := retag(twoApps, m, map[string]string{"nope": "1"}); err == nil {
		t.Fatal("expected an error for an app with no tag line")
	}
}

func TestNextVersion(t *testing.T) {
	if got := nextVersion("1.4.2", false); got != "1.5.0" {
		t.Fatalf("minor: %s", got)
	}
	if got := nextVersion("1.4.2", true); got != "2.0.0" {
		t.Fatalf("major: %s", got)
	}
}

func TestPrunableKeepsTheNewestVersions(t *testing.T) {
	versions := func(vs ...string) catalog.Template {
		tpl := catalog.Template{Name: "x"}
		for _, v := range vs {
			tpl.Versions = append(tpl.Versions, catalog.Version{Version: v})
		}
		return tpl
	}
	if got := prunable(versions("1.3.0", "1.2.0", "1.1.0", "1.0.0")); len(got) != 0 {
		t.Errorf("four versions plus the new one fit, got %v", got)
	}
	got := prunable(versions("1.6.0", "1.5.0", "1.4.0", "1.3.0", "1.2.0", "1.1.0"))
	if strings.Join(got, ",") != "1.2.0,1.1.0" {
		t.Errorf("pruned %v, want the two oldest", got)
	}

	chained := versions("2.2.0", "2.1.0", "2.0.0", "1.9.0", "1.8.0", "1.7.0", "1.6.0")
	chained.Versions[1].Release = &catalog.Release{RequiresFrom: "1.8.0"}
	chained.Versions[4].Release = &catalog.Release{RequiresFrom: "1.6.0"}
	if got := prunable(chained); strings.Join(got, ",") != "1.7.0" {
		t.Errorf("pruned %v, want only 1.7.0: 1.8.0 and 1.6.0 are upgrade stepping stones", got)
	}
}

func TestSecretWarnings(t *testing.T) {
	m, err := manifest.Parse([]byte(`
apiVersion: miabi.io/v1
kind: Template
metadata: {name: demo, displayName: Demo, version: 1.0.0}
inputs:
  - {key: admin_password, type: password}
  - {key: site, type: string}
databases:
  - {name: db, engine: postgres}
configs:
  - name: app
    files:
      leaks.yaml: "pw: {{ .inputs.admin_password }}"
      db.yaml: "url: {{ .databases.db.uri }}"
      safe.yaml: "site: {{ .inputs.site }}\npw: ${{ env.PW }}\nhost: {{ .databases.db.host }}"
applications:
  - name: web
    image: demo
    env: {PW: "{{ .inputs.admin_password }}", KEY: "${{ secrets.API_KEY }}"}
    secretEnv: [PW]
    mounts:
      - {config: app, path: /etc/app}
`))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(secretWarnings(m), "\n")
	for _, want := range []string{"API_KEY", "file db.yaml", "file leaks.yaml"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "safe.yaml") {
		t.Errorf("safe.yaml flagged:\n%s", got)
	}
}

const withJobs = `apiVersion: miabi.io/v1
kind: Template
metadata:
  name: demo
  displayName: Demo
  version: 1.0.0
databases:
  - name: db
    engine: postgres
jobs:
  - name: web
    app: web
    image: demo/migrate
    tag: "1.0"
    runPolicy: beforeRelease
    timeoutSeconds: 60
    command: [migrate]
    env:
      DB: "{{ .databases.db.uri }}"
  - name: cleanup
    app: web
    schedule: "@daily"
    command: [cleanup]
applications:
  - name: web
    image: demo/web
    tag: "1.0"
`

func TestJobImagesAreTrackedApartFromApps(t *testing.T) {
	m, err := manifest.Parse([]byte(withJobs))
	if err != nil {
		t.Fatal(err)
	}
	if specs := catalog.ImageSpecs(m); len(specs) != 2 || specs[1].Name != "job/web" {
		t.Fatalf("specs = %+v; want the app and the job with its own image", specs)
	}
	out, changes, err := retag(withJobs, m, map[string]string{"job/web": "2.0"})
	if err != nil {
		t.Fatal(err)
	}
	next, err := manifest.Parse([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if next.Jobs[0].Tag != "2.0" || next.Applications[0].Tag != "1.0" || len(changes) != 1 {
		t.Errorf("job tag = %s, app tag = %s, changes = %v", next.Jobs[0].Tag, next.Applications[0].Tag, changes)
	}

	var rel catalog.Release
	rel.SetPins(map[string]string{"web": "sha256:a", "job/web": "sha256:b"})
	if rel.Images["web"] != "sha256:a" || rel.JobImages["web"] != "sha256:b" || len(rel.Pins()) != 2 {
		t.Errorf("release = %+v", rel)
	}
}

func TestJobWarnings(t *testing.T) {
	m, err := manifest.Parse([]byte(withJobs))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(jobWarnings(m), "\n")
	for _, want := range []string{"minMiabi", "never retries", "reads a database"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	m.Metadata.MinMiabi, m.Jobs[0].BackoffLimit, m.Jobs[0].Env = jobsMinMiabi, 2, nil
	if got := jobWarnings(m); len(got) != 0 {
		t.Errorf("warnings = %v", got)
	}
}

func TestInstalledJobs(t *testing.T) {
	m, err := manifest.Parse([]byte(withJobs))
	if err != nil {
		t.Fatal(err)
	}
	m.Inputs = []manifest.Input{{Key: "tidy", Type: manifest.InputBool, Default: "true"}}
	m.Jobs[1].When = &manifest.Condition{Input: "tidy"}
	if n := installedJobs(m, nil); n != 2 {
		t.Errorf("default answers = %d jobs", n)
	}
	if n := installedJobs(m, map[string]string{"tidy": "false"}); n != 1 {
		t.Errorf("tidy off = %d jobs", n)
	}
}
