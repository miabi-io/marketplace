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

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jkaninda/okapi"
	"github.com/miabi-io/marketplace/internal/catalog"
)

func newTestServer(t *testing.T) (*okapi.Okapi, *catalog.Catalog) {
	t.Helper()
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	app := okapi.New()
	Register(app, cat, nil)
	return app, cat
}

func get(app *okapi.Okapi, path, etag string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}

func TestCatalogListsEveryTemplateWithoutManifests(t *testing.T) {
	app, cat := newTestServer(t)
	rec := get(app, "/v1/catalog", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var doc catalog.Document
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Templates) != len(cat.Templates()) || doc.ETag != cat.ETag() {
		t.Fatalf("got %d templates (etag %s), want %d (%s)", len(doc.Templates), doc.ETag, len(cat.Templates()), cat.ETag())
	}
	first := doc.Templates[0]
	if first.Installable == "" || len(first.Releases) == 0 || first.Releases[0].Digest == "" {
		t.Fatalf("incomplete entry %+v", first)
	}
	if m := get(app, first.Releases[0].ManifestURL, ""); m.Code != http.StatusOK {
		t.Errorf("manifest_url %s returned %d", first.Releases[0].ManifestURL, m.Code)
	}
	if rec := get(app, "/v1/catalog", cat.ETag()); rec.Code != http.StatusNotModified {
		t.Errorf("conditional GET returned %d", rec.Code)
	}
}

func TestCatalogSourceFilter(t *testing.T) {
	app, _ := newTestServer(t)
	var doc catalog.Document
	if err := json.Unmarshal(get(app, "/v1/catalog?source=community", "").Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	for _, tpl := range doc.Templates {
		if tpl.Source != catalog.SourceCommunity {
			t.Fatalf("%s has source %s", tpl.Name, tpl.Source)
		}
	}
}

func TestExportIsDeprecated(t *testing.T) {
	app, _ := newTestServer(t)
	rec := get(app, "/v1/export", "")
	if rec.Header().Get("Deprecation") == "" || rec.Header().Get("Link") != `</v1/catalog>; rel="successor-version"` {
		t.Errorf("missing deprecation headers: %v", rec.Header())
	}
}
