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
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/miabi-io/marketplace/internal/catalog"
	"github.com/miabi-io/marketplace/internal/registry"
)

// Headings of .github/ISSUE_TEMPLATE/update-template.yml; renaming a field there breaks the bot.
const (
	updateFieldTemplate = "Template"
	updateFieldTags     = "New image tags"
	updateFieldNotes    = "What changed"
	updateFieldBreaking = "Breaking change"
)

var (
	templateNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	// The OCI tag grammar; anything else would be written into template.yaml as-is.
	imageTagRe = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]{0,127}$`)
)

type updateRequest struct {
	Template string
	Tags     map[string]string
	Notes    string
	Breaking bool
}

type updateResult struct {
	OK     bool     `json:"ok"`
	Errors []string `json:"errors,omitempty"`
	bumpResult
}

func parseUpdateRequest(body string) (updateRequest, []string) {
	f := parseIssueForm(body)
	req := updateRequest{
		Template: strings.ToLower(strings.TrimSpace(f[updateFieldTemplate])),
		Notes:    f[updateFieldNotes],
		Tags:     map[string]string{},
		Breaking: strings.Contains(strings.ToLower(f[updateFieldBreaking]), "[x]"),
	}
	var errs []string
	if !templateNameRe.MatchString(req.Template) {
		errs = append(errs, "**Template** must be a template name such as `posta`.")
	}
	for _, line := range strings.FieldsFunc(stripFence(f[updateFieldTags]), func(r rune) bool { return r == '\n' || r == ',' }) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		app, tag, ok := strings.Cut(line, "=")
		app, tag = strings.TrimSpace(app), strings.TrimSpace(tag)
		switch {
		case !ok || app == "" || tag == "":
			errs = append(errs, fmt.Sprintf("`%s` in **New image tags** is not `app=tag`.", line))
		case !imageTagRe.MatchString(tag):
			errs = append(errs, fmt.Sprintf("`%s` is not a valid image tag.", tag))
		default:
			req.Tags[app] = tag
		}
	}
	return req, errs
}

// runUpdateRequest always writes its result so the workflow can explain a rejection on the issue; only I/O failures return an error.
func runUpdateRequest(bodyPath, resultPath, today string) error {
	body, err := os.ReadFile(bodyPath)
	if err != nil {
		return err
	}
	res := prepareUpdate(context.Background(), string(body), today, bumpOne)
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

type bumpFunc func(ctx context.Context, cache *tagCache, t catalog.Template, opt bumpOptions) (*bumpResult, error)

func prepareUpdate(ctx context.Context, body, today string, bump bumpFunc) *updateResult {
	res := &updateResult{}
	req, errs := parseUpdateRequest(body)
	if len(errs) > 0 {
		res.Errors = errs
		return res
	}
	cat, err := catalog.Load()
	if err != nil {
		res.Errors = []string{err.Error()}
		return res
	}
	t, ok := cat.Get(req.Template)
	if !ok {
		res.Errors = []string{fmt.Sprintf("There is no template named `%s`. To add one, use the **Submit a template** form.", req.Template)}
		return res
	}
	for _, a := range catalog.ImageSpecs(t.Latest().Manifest) {
		if tag, ok := req.Tags[a.Name]; ok && registry.Older(a.Tag, tag) {
			res.Errors = append(res.Errors, fmt.Sprintf("`%s=%s` is older than the current `%s`.", a.Name, tag, a.Tag))
		}
	}
	if len(res.Errors) > 0 {
		return res
	}
	r, err := bump(ctx, newTagCache(), *t, bumpOptions{
		major: req.Breaking, today: today, setTags: req.Tags, notes: req.Notes, breaking: req.Breaking,
	})
	switch {
	case err != nil:
		res.Errors = []string{err.Error()}
	case r == nil && len(req.Tags) > 0:
		res.Errors = []string{fmt.Sprintf("`%s` already runs those tags.", req.Template)}
	case r == nil:
		res.Errors = []string{fmt.Sprintf("No newer image tag was found for `%s`. Name the tags in **New image tags**, for example `server=1.2.3`.", req.Template)}
	default:
		res.OK, res.bumpResult = true, *r
	}
	return res
}
