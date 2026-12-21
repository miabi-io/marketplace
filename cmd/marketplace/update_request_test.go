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
	"strings"
	"testing"

	"github.com/miabi-io/marketplace/internal/catalog"
)

func updateBody(template, tags, notes string, breaking bool) string {
	box := "- [ ] Installs need manual steps to upgrade"
	if breaking {
		box = "- [X] Installs need manual steps to upgrade"
	}
	return "### Template\n\n" + template + "\n\n### New image tags\n\n```text\n" + tags + "\n```\n\n### What changed\n\n" + notes + "\n\n### Breaking change\n\n" + box + "\n"
}

func TestParseUpdateRequest(t *testing.T) {
	req, errs := parseUpdateRequest(updateBody("Posta", "server=0.24.0\nworker = 0.24.0", "Adds X.", true))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if req.Template != "posta" || req.Tags["server"] != "0.24.0" || req.Tags["worker"] != "0.24.0" || !req.Breaking || req.Notes != "Adds X." {
		t.Fatalf("unexpected %+v", req)
	}

	empty, errs := parseUpdateRequest(updateBody("posta", "", "_No response_", false))
	if len(errs) > 0 || len(empty.Tags) != 0 || empty.Notes != "" || empty.Breaking {
		t.Fatalf("empty optional fields: %+v %v", empty, errs)
	}

	for _, bad := range []string{
		updateBody("../posta", "", "", false),
		updateBody("posta", "server", "", false),
		updateBody("posta", "server=0.24.0; rm -rf /", "", false),
	} {
		if _, errs := parseUpdateRequest(bad); len(errs) == 0 {
			t.Errorf("expected a rejection for %q", bad)
		}
	}
}

func TestPrepareUpdate(t *testing.T) {
	var got bumpOptions
	fake := func(_ context.Context, _ *tagCache, tpl catalog.Template, opt bumpOptions) (*bumpResult, error) {
		got = opt
		if len(opt.setTags) == 0 {
			return nil, nil
		}
		return &bumpResult{Template: tpl.Name, From: "1.8.0", To: "2.0.0", Breaking: opt.breaking}, nil
	}
	ctx := context.Background()

	res := prepareUpdate(ctx, updateBody("posta", "server=0.24.0", "Moves to v1 API.", true), "2026-12-21", fake)
	if !res.OK || res.To != "2.0.0" || !got.breaking || !got.major || got.notes != "Moves to v1 API." || got.setTags["server"] != "0.24.0" {
		t.Fatalf("unexpected result %+v with options %+v", res, got)
	}

	if res := prepareUpdate(ctx, updateBody("posta", "", "", false), "2026-12-21", fake); res.OK || !strings.Contains(res.Errors[0], "No newer image tag") {
		t.Fatalf("nothing to bump: %+v", res)
	}
	if res := prepareUpdate(ctx, updateBody("posta", "server=0.1.0", "", false), "2026-12-21", fake); res.OK || !strings.Contains(res.Errors[0], "older than") {
		t.Fatalf("downgrade: %+v", res)
	}
	if res := prepareUpdate(ctx, updateBody("no-such-template", "", "", false), "2026-12-21", fake); res.OK || !strings.Contains(res.Errors[0], "Submit a template") {
		t.Fatalf("unknown template: %+v", res)
	}
}
