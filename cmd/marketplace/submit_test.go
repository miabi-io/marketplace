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
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miabi-io/marketplace/internal/catalog"
	"gopkg.in/yaml.v3"
)

func TestFormHeadings(t *testing.T) {
	data, err := os.ReadFile("../../.github/ISSUE_TEMPLATE/submit-template.yml")
	if err != nil {
		t.Fatal(err)
	}
	var form struct {
		Body []struct {
			Attributes struct {
				Label string `yaml:"label"`
			} `yaml:"attributes"`
		} `yaml:"body"`
	}
	if err := yaml.Unmarshal(data, &form); err != nil {
		t.Fatal(err)
	}
	labels := map[string]bool{}
	for _, b := range form.Body {
		labels[b.Attributes.Label] = true
	}
	for _, f := range []string{fieldTemplate, fieldDescription, fieldUpstream, fieldNotes} {
		if !labels[f] {
			t.Errorf("issue form has no field labelled %q", f)
		}
	}
}

func issueBody(manifest, description, upstream, notes string) string {
	return "### template.yaml\r\n\r\n```yaml\r\n" + manifest + "\r\n```\r\n\r\n" +
		"### What it is\r\n\r\n" + description + "\r\n\r\n" +
		"### Upstream project\r\n\r\n" + upstream + "\r\n\r\n" +
		"### Release notes\r\n\r\n" + notes + "\r\n\r\n" +
		"### Checks\r\n\r\n- [X] I installed this template\r\n"
}

func testManifest(name, version string) string {
	return "apiVersion: miabi.io/v1\nkind: Template\nmetadata:\n  name: " + name +
		"\n  displayName: Test App\n  version: " + version +
		"\napplications:\n  - name: web\n    image: nginx:1.27.0\n    ports:\n      - container: 80\n"
}

func TestParseIssueForm(t *testing.T) {
	f := parseIssueForm(issueBody("a: 1", "An app.\n\nTwo paragraphs.", "https://github.com/o/r", noResponse))
	if got := stripFence(f[fieldTemplate]); got != "a: 1" {
		t.Errorf("template = %q", got)
	}
	if f[fieldDescription] != "An app.\n\nTwo paragraphs." {
		t.Errorf("description = %q", f[fieldDescription])
	}
	if f[fieldNotes] != "" {
		t.Errorf("_No response_ should read as empty, got %q", f[fieldNotes])
	}
}

func TestStripFenceNested(t *testing.T) {
	if got := stripFence("```yaml\n```yaml\na: 1\n```\n```"); got != "a: 1" {
		t.Errorf("got %q", got)
	}
}

func TestTierFromStats(t *testing.T) {
	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	adopted := upstreamStats{Stars: 5000, FirstRelease: now.AddDate(-3, 0, 0), LastRelease: now.AddDate(0, -1, 0), FromReleases: true}
	if tier, _ := tierFromStats(adopted, now); tier != catalog.SourceOfficial {
		t.Errorf("established project got %s", tier)
	}
	for name, mutate := range map[string]func(*upstreamStats){
		"few stars": func(s *upstreamStats) { s.Stars = 499 },
		"young":     func(s *upstreamStats) { s.FirstRelease = now.AddDate(0, -6, 0) },
		"idle":      func(s *upstreamStats) { s.LastRelease = now.AddDate(-2, 0, 0) },
		"archived":  func(s *upstreamStats) { s.Archived = true },
	} {
		st := adopted
		mutate(&st)
		if tier, reason := tierFromStats(st, now); tier != catalog.SourceCommunity || reason == "" {
			t.Errorf("%s: got %s (%s)", name, tier, reason)
		}
	}
}

func testOptions(t *testing.T, tier string, signals func(context.Context, string) (upstreamStats, error)) submitOptions {
	return submitOptions{author: "octocat", tier: tier, today: "2026-12-21", root: t.TempDir(),
		now: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC), signals: signals,
		publisher: func(context.Context, string, string) (bool, error) { return false, nil }}
}

func TestPrepareVerifiedPublisher(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	opt := testOptions(t, catalog.SourceCommunity, nil)
	opt.publisher = func(_ context.Context, upstream, author string) (bool, error) {
		return upstream == "https://github.com/octocat/app" && author == "octocat", nil
	}
	body := issueBody(testManifest("zz-submission-test", "1.0.0"), "Serves pages.", "https://github.com/octocat/app", "")
	res := prepareSubmission(context.Background(), cat, body, opt)
	if !res.OK || !res.Verified {
		t.Fatalf("expected a verified submission, got %+v", res)
	}
	meta, _ := os.ReadFile(filepath.Join(opt.root, "community", "zz-submission-test", "metadata.yaml"))
	if !strings.Contains(string(meta), "verified: true") {
		t.Errorf("metadata.yaml = %s", meta)
	}
}

func TestPrepareNewCommunityTemplate(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	young := func(context.Context, string) (upstreamStats, error) {
		return upstreamStats{Stars: 12, FirstRelease: time.Now(), LastRelease: time.Now()}, nil
	}
	opt := testOptions(t, tierAuto, young)
	body := issueBody(testManifest("zz-submission-test", "1.0.0"), "Serves pages.", "https://github.com/o/r", "First release.")
	res := prepareSubmission(context.Background(), cat, body, opt)
	if !res.OK || res.Source != catalog.SourceCommunity || res.Update {
		t.Fatalf("unexpected result %+v", res)
	}
	base := filepath.Join(opt.root, "community", "zz-submission-test")
	for _, f := range []string{"README.md", "metadata.yaml", "1.0.0/template.yaml", "1.0.0/release.yaml"} {
		if _, err := os.Stat(filepath.Join(base, f)); err != nil {
			t.Errorf("missing %s: %v", f, err)
		}
	}
	meta, _ := os.ReadFile(filepath.Join(base, "metadata.yaml"))
	if !strings.Contains(string(meta), "maintainer: octocat") || !strings.Contains(string(meta), "sourceRepo: https://github.com/o/r") {
		t.Errorf("metadata.yaml = %s", meta)
	}
}

func TestPrepareTierOverrideAndSignalFailure(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	failing := func(context.Context, string) (upstreamStats, error) { return upstreamStats{}, errors.New("boom") }
	body := issueBody(testManifest("zz-submission-test", "1.0.0"), "Serves pages.", "https://gitlab.com/o/r", "")

	if res := prepareSubmission(context.Background(), cat, body, testOptions(t, tierAuto, failing)); res.Source != catalog.SourceCommunity {
		t.Errorf("unavailable signals must fall back to community, got %+v", res)
	}
	if res := prepareSubmission(context.Background(), cat, body, testOptions(t, catalog.SourceOfficial, failing)); res.Source != catalog.SourceOfficial {
		t.Errorf("maintainer label must win, got %+v", res)
	}
}

func TestPrepareRejects(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	latest := cat.Templates()[0]
	cases := map[string]string{
		"invalid manifest":  issueBody("apiVersion: v0", "x", "", ""),
		"published version": issueBody(testManifest(latest.Name, latest.Latest().Version), "", "", ""),
		"older version":     issueBody(testManifest(latest.Name, "0.0.1"), "", "", ""),
		"bad version":       issueBody(testManifest("zz-submission-test", "1.0"), "x", "", ""),
		"no description":    issueBody(testManifest("zz-submission-test", "1.0.0"), noResponse, "", ""),
		"latest tag":        issueBody(strings.Replace(testManifest("zz-submission-test", "1.0.0"), "nginx:1.27.0", "nginx:latest", 1), "x", "", ""),
	}
	for name, body := range cases {
		res := prepareSubmission(context.Background(), cat, body, testOptions(t, catalog.SourceCommunity, nil))
		if res.OK || len(res.Errors) == 0 {
			t.Errorf("%s: expected a rejection, got %+v", name, res)
		}
	}
}

func TestPinnedImage(t *testing.T) {
	for ref, want := range map[string]bool{
		"nginx":                       false,
		"nginx:latest":                false,
		"registry:5000/team/app":      false,
		"nginx:1.27.0":                true,
		"registry:5000/team/app:v2":   true,
		"ghcr.io/o/app@sha256:abcdef": true,
	} {
		if got := pinnedImage(ref); got != want {
			t.Errorf("pinnedImage(%q) = %v, want %v", ref, got, want)
		}
	}
}

func TestLastPage(t *testing.T) {
	link := `<https://api.github.com/repositories/1/releases?per_page=1&page=2>; rel="next", <https://api.github.com/repositories/1/releases?per_page=1&page=87>; rel="last"`
	if got := lastPage(link); got != 87 {
		t.Errorf("got %d", got)
	}
}

func TestPrepareAcceptsASeparateTag(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	for tag, ok := range map[string]bool{"1.27.0": true, "latest": false} {
		raw := strings.Replace(testManifest("zz-submission-test", "1.0.0"), "nginx:1.27.0", "nginx\n    tag: \""+tag+"\"", 1)
		res := prepareSubmission(context.Background(), cat, issueBody(raw, "x", "", ""), testOptions(t, catalog.SourceCommunity, nil))
		if res.OK != ok {
			t.Errorf("tag %s: %+v", tag, res)
		}
	}
}
