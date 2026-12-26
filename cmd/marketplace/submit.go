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
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/miabi-io/marketplace/internal/catalog"
	"github.com/miabi-io/marketplace/manifest"
	"gopkg.in/yaml.v3"
)

// Headings of the issue form fields; TestFormHeadings keeps them in step with submit-template.yml.
const (
	fieldTemplate    = "template.yaml"
	fieldDescription = "What it is"
	fieldUpstream    = "Upstream project"
	fieldNotes       = "Release notes"
)

const (
	adoptedMinStars     = 500
	adoptedMinAge       = 365 * 24 * time.Hour
	adoptedMaxIdle      = 365 * 24 * time.Hour
	tierAuto            = "auto"
	noResponse          = "_No response_"
	githubAPI           = "https://api.github.com"
	submissionUserAgent = "miabi-marketplace-submission"
)

var versionDirRe = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

type submitOptions struct {
	bodyPath string
	author   string
	tier     string
	today    string
	root     string
	now      time.Time
	signals  func(ctx context.Context, upstream string) (upstreamStats, error)
	// publisher reports whether author speaks for the upstream project.
	publisher func(ctx context.Context, upstream, author string) (bool, error)
}

type submitResult struct {
	OK         bool     `json:"ok"`
	Errors     []string `json:"errors,omitempty"`
	Notes      []string `json:"notes,omitempty"`
	Name       string   `json:"name,omitempty"`
	Display    string   `json:"display_name,omitempty"`
	Version    string   `json:"version,omitempty"`
	Source     string   `json:"source,omitempty"`
	Dir        string   `json:"dir,omitempty"`
	Update     bool     `json:"update"`
	Verified   bool     `json:"verified"`
	TierReason string   `json:"tier_reason,omitempty"`
}

type upstreamStats struct {
	Stars        int
	Archived     bool
	FirstRelease time.Time
	LastRelease  time.Time
	FromReleases bool
}

func (r *submitResult) fail(format string, a ...any) *submitResult {
	r.Errors = append(r.Errors, fmt.Sprintf(format, a...))
	return r
}

// submit always writes its result so the workflow can explain a rejection on the issue; only I/O failures return an error.
func submit(opt submitOptions, resultPath string) error {
	body, err := os.ReadFile(opt.bodyPath)
	if err != nil {
		return err
	}
	cat, err := catalog.Load()
	if err != nil {
		return err
	}
	res := prepareSubmission(context.Background(), cat, string(body), opt)
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return err
	}
	if resultPath == "" {
		_, err = os.Stdout.Write(append(data, '\n'))
		return err
	}
	return os.WriteFile(resultPath, append(data, '\n'), 0o644)
}

func prepareSubmission(ctx context.Context, cat *catalog.Catalog, body string, opt submitOptions) *submitResult {
	res := &submitResult{}
	fields := parseIssueForm(body)

	raw := stripFence(fields[fieldTemplate])
	if raw == "" {
		return res.fail("The `%s` field is empty.", fieldTemplate)
	}
	m, err := manifest.Parse([]byte(raw))
	if err != nil {
		return res.fail("`template.yaml` is not a valid manifest: %v", err)
	}
	res.Name, res.Display, res.Version = m.Metadata.Name, m.Metadata.DisplayName, m.Metadata.Version
	if !versionDirRe.MatchString(res.Version) {
		return res.fail("`metadata.version` must be MAJOR.MINOR.PATCH (for example 1.0.0), got %q.", res.Version)
	}
	for _, a := range catalog.ImageSpecs(m) {
		ref := a.Image
		if a.Tag != "" {
			ref += ":" + a.Tag
		}
		if !pinnedImage(ref) {
			res.fail("`%s` uses `%s`: pin an explicit tag other than `latest`.", a.Name, ref)
		}
	}
	if len(res.Errors) > 0 {
		return res
	}
	upstream := fields[fieldUpstream]
	description := strings.TrimSpace(fields[fieldDescription])
	notes := strings.TrimSpace(fields[fieldNotes])

	if existing, ok := cat.Get(res.Name); ok {
		res.Update, res.Source = true, existing.Source
		res.TierReason = "update of an existing " + existing.Source + " template"
		if _, dup := existing.FindVersion(res.Version); dup {
			return res.fail("`%s` %s is already published; versions are immutable, so raise `metadata.version`.", res.Name, res.Version)
		}
		if latest := existing.Latest().Version; manifest.CompareVersions(res.Version, latest) <= 0 {
			return res.fail("`metadata.version` %s must be newer than the published %s.", res.Version, latest)
		}
		if mt := existing.Meta.Maintainer; mt != "" && !strings.EqualFold(mt, opt.author) {
			res.Notes = append(res.Notes, fmt.Sprintf("The listed maintainer of `%s` is @%s, not the submitter.", res.Name, mt))
		}
	} else {
		if description == "" {
			return res.fail("The `%s` field is required for a new template: it becomes the README.", fieldDescription)
		}
		res.Source, res.TierReason = decideTier(ctx, upstream, opt)
		res.Verified = isPublisher(ctx, upstream, opt)
		if res.Verified {
			res.Notes = append(res.Notes, fmt.Sprintf("Marked **Verified**: @%s owns the upstream repository or is a public member of its organization.", opt.author))
		}
	}

	res.Dir = filepath.Join(res.Source, res.Name, res.Version)
	if err := writeSubmission(opt, res, raw, description, upstream, notes); err != nil {
		return res.fail("Could not write the template: %v", err)
	}
	res.OK = true
	return res
}

func decideTier(ctx context.Context, upstream string, opt submitOptions) (string, string) {
	switch opt.tier {
	case catalog.SourceOfficial, catalog.SourceCommunity:
		return opt.tier, "set by a maintainer (tier:" + opt.tier + " label)"
	}
	if upstream == "" {
		return catalog.SourceCommunity, "no upstream project given"
	}
	signals := opt.signals
	if signals == nil {
		signals = githubSignals
	}
	st, err := signals(ctx, upstream)
	if err != nil {
		return catalog.SourceCommunity, "upstream signals unavailable (" + err.Error() + ")"
	}
	return tierFromStats(st, opt.now)
}

func isPublisher(ctx context.Context, upstream string, opt submitOptions) bool {
	if opt.author == "" || upstream == "" {
		return false
	}
	check := opt.publisher
	if check == nil {
		check = githubPublisher
	}
	ok, err := check(ctx, upstream, opt.author)
	return err == nil && ok
}

// githubPublisher accepts the repo owner itself or a public member of the owning org; private membership is invisible to the API.
func githubPublisher(ctx context.Context, upstream, author string) (bool, error) {
	owner, _, err := githubRepo(upstream)
	if err != nil {
		return false, err
	}
	if strings.EqualFold(owner, author) {
		return true, nil
	}
	gh := ghClient{token: os.Getenv("GITHUB_TOKEN")}
	status, err := gh.status(ctx, "/orgs/"+owner+"/public_members/"+author)
	if err != nil {
		return false, err
	}
	return status == http.StatusNoContent, nil
}

// tierFromStats treats a project as adopted when it is popular, established and still maintained.
func tierFromStats(st upstreamStats, now time.Time) (string, string) {
	basis := "releases"
	if !st.FromReleases {
		basis = "repository age and last push, no GitHub releases"
	}
	summary := fmt.Sprintf("%d stars, first %s, last %s; %s",
		st.Stars, st.FirstRelease.Format(time.DateOnly), st.LastRelease.Format(time.DateOnly), basis)
	var missing []string
	if st.Archived {
		missing = append(missing, "the repository is archived")
	}
	if st.Stars < adoptedMinStars {
		missing = append(missing, fmt.Sprintf("fewer than %d stars", adoptedMinStars))
	}
	if now.Sub(st.FirstRelease) < adoptedMinAge {
		missing = append(missing, "first release less than a year ago")
	}
	if now.Sub(st.LastRelease) > adoptedMaxIdle {
		missing = append(missing, "no release in the last 12 months")
	}
	if len(missing) == 0 {
		return catalog.SourceOfficial, "adopted upstream project (" + summary + ")"
	}
	return catalog.SourceCommunity, "newer or less active upstream: " + strings.Join(missing, ", ") + " (" + summary + ")"
}

func writeSubmission(opt submitOptions, res *submitResult, raw, description, upstream, notes string) error {
	dir := filepath.Join(opt.root, res.Dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if !strings.HasSuffix(raw, "\n") {
		raw += "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "template.yaml"), []byte(raw), 0o644); err != nil {
		return err
	}
	if err := writeRelease(dir, &catalog.Release{Released: opt.today, Notes: notes}); err != nil {
		return err
	}
	if res.Update {
		return nil
	}
	base := filepath.Join(opt.root, res.Source, res.Name)
	readme := "# " + res.Display + "\n\n" + description + "\n"
	if err := os.WriteFile(filepath.Join(base, "README.md"), []byte(readme), 0o644); err != nil {
		return err
	}
	meta := struct {
		SourceRepo string `yaml:"sourceRepo,omitempty"`
		Maintainer string `yaml:"maintainer"`
		Verified   bool   `yaml:"verified,omitempty"`
	}{Maintainer: opt.author, Verified: res.Verified}
	if u, err := url.Parse(upstream); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
		meta.SourceRepo = upstream
	}
	data, err := yaml.Marshal(meta)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(base, "metadata.yaml"), data, 0o644)
}

func pinnedImage(ref string) bool {
	if strings.Contains(ref, "@") {
		return true
	}
	name := ref[strings.LastIndex(ref, "/")+1:]
	i := strings.LastIndex(name, ":")
	return i >= 0 && name[i+1:] != "" && name[i+1:] != "latest"
}

// parseIssueForm maps each "### heading" of a rendered issue form to its trimmed value.
func parseIssueForm(body string) map[string]string {
	out := map[string]string{}
	var heading string
	var buf []string
	flush := func() {
		if heading != "" {
			v := strings.TrimSpace(strings.Join(buf, "\n"))
			if v == noResponse {
				v = ""
			}
			out[heading] = v
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if h, ok := strings.CutPrefix(line, "### "); ok {
			flush()
			heading, buf = strings.TrimSpace(h), nil
			continue
		}
		buf = append(buf, line)
	}
	flush()
	return out
}

// stripFence unwraps the ```yaml block the form renders, and a second one a contributor pasted inside it.
func stripFence(s string) string {
	for range 2 {
		s = strings.TrimSpace(s)
		if !strings.HasPrefix(s, "```") || !strings.HasSuffix(s, "```") || len(s) < 6 {
			break
		}
		s = strings.TrimSuffix(s, "```")
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		} else {
			s = ""
		}
	}
	return strings.TrimSpace(s)
}

var githubRepoRe = regexp.MustCompile(`^/([A-Za-z0-9-]+)/([A-Za-z0-9._-]+?)(?:\.git)?(?:/.*)?$`)

func githubSignals(ctx context.Context, upstream string) (upstreamStats, error) {
	owner, name, err := githubRepo(upstream)
	if err != nil {
		return upstreamStats{}, err
	}
	repo := owner + "/" + name
	gh := ghClient{token: os.Getenv("GITHUB_TOKEN")}

	var info struct {
		Stars    int       `json:"stargazers_count"`
		Archived bool      `json:"archived"`
		Created  time.Time `json:"created_at"`
		Pushed   time.Time `json:"pushed_at"`
	}
	if _, err := gh.get(ctx, "/repos/"+repo, &info); err != nil {
		return upstreamStats{}, err
	}
	st := upstreamStats{Stars: info.Stars, Archived: info.Archived, FirstRelease: info.Created, LastRelease: info.Pushed}

	type release struct {
		Published time.Time `json:"published_at"`
	}
	var newest []release
	link, err := gh.get(ctx, "/repos/"+repo+"/releases?per_page=1", &newest)
	if err != nil {
		return upstreamStats{}, err
	}
	if len(newest) == 0 {
		return st, nil
	}
	st.FromReleases, st.LastRelease, st.FirstRelease = true, newest[0].Published, newest[0].Published
	if last := lastPage(link); last > 1 {
		var oldest []release
		if _, err := gh.get(ctx, "/repos/"+repo+"/releases?per_page=1&page="+strconv.Itoa(last), &oldest); err != nil {
			return upstreamStats{}, err
		}
		if len(oldest) > 0 {
			st.FirstRelease = oldest[0].Published
		}
	}
	return st, nil
}

func githubRepo(upstream string) (owner, name string, err error) {
	u, err := url.Parse(strings.TrimSpace(upstream))
	if err != nil || !strings.EqualFold(u.Host, "github.com") {
		return "", "", errors.New("signals are read from GitHub only")
	}
	mm := githubRepoRe.FindStringSubmatch(u.Path)
	if mm == nil {
		return "", "", errors.New("not a github.com/owner/repo URL")
	}
	return mm[1], mm[2], nil
}

type ghClient struct {
	token string
}

func (c ghClient) do(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, githubAPI+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", submissionUserAgent)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	client := &http.Client{Timeout: 20 * time.Second}
	return client.Do(req)
}

func (c ghClient) status(ctx context.Context, path string) (int, error) {
	resp, err := c.do(ctx, path)
	if err != nil {
		return 0, err
	}
	resp.Body.Close()
	return resp.StatusCode, nil
}

func (c ghClient) get(ctx context.Context, path string, v any) (string, error) {
	resp, err := c.do(ctx, path)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API %s: %s", path, resp.Status)
	}
	return resp.Header.Get("Link"), json.NewDecoder(resp.Body).Decode(v)
}

var lastPageRe = regexp.MustCompile(`[?&]page=(\d+)>;\s*rel="last"`)

func lastPage(link string) int {
	m := lastPageRe.FindStringSubmatch(link)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}
