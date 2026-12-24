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
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jkaninda/okapi"
	"github.com/miabi-io/marketplace/internal/catalog"
	"github.com/miabi-io/marketplace/internal/pgtest"
	"github.com/miabi-io/marketplace/internal/usage"
)

func post(app *okapi.Okapi, body string) int {
	req := httptest.NewRequest(http.MethodPost, "/v1/telemetry/templates", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec.Code
}

func TestUsageEndpoint(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	store, err := usage.Open(context.Background(), pgtest.URL(t))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app := okapi.New()
	Register(app, cat, usage.NewService(store))

	valid := `{"schema":1,"installation_id":"` + strings.Repeat("ab", 32) + `","templates":[{"name":"ghost","installs":2,"active":1}]}`
	cases := []struct {
		body string
		want int
	}{
		{valid, http.StatusNoContent},
		{`{"schema":1,"installation_id":"nope"}`, http.StatusBadRequest},
		{`not json`, http.StatusBadRequest},
		{`{"schema":1,"pad":"` + strings.Repeat("x", usage.MaxBodyBytes) + `"}`, http.StatusRequestEntityTooLarge},
	}
	for _, c := range cases {
		if got := post(app, c.body); got != c.want {
			t.Errorf("POST %.40s… = %d, want %d", c.body, got, c.want)
		}
	}
}

func TestStorefrontOutlivesTheUsageDatabase(t *testing.T) {
	cat, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	valid := `{"schema":1,"installation_id":"` + strings.Repeat("ab", 32) + `"}`

	off := okapi.New()
	Register(off, cat, nil)
	if got := post(off, valid); got != http.StatusServiceUnavailable {
		t.Errorf("without a database = %d, want 503", got)
	}

	store, err := usage.Open(context.Background(), "postgres://nobody@127.0.0.1:1/none?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	down := okapi.New()
	Register(down, cat, usage.NewService(store))
	if got := post(down, valid); got != http.StatusServiceUnavailable {
		t.Errorf("report while the database is down = %d, want 503", got)
	}
	for _, path := range []string{"/healthz", "/metrics", "/v1/catalog"} {
		if rec := get(down, path, ""); rec.Code != http.StatusOK {
			t.Errorf("%s while the database is down = %d, want 200", path, rec.Code)
		}
	}
}
