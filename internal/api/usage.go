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
	"errors"
	"io"
	"net/http"

	"github.com/jkaninda/logger"
	"github.com/jkaninda/okapi"
	"github.com/miabi-io/marketplace/internal/usage"
)

func registerUsage(app *okapi.Okapi, h *Handlers) {
	app.Post("/v1/telemetry/templates", h.ReportUsage,
		okapi.DocSummary("Report template usage"),
		okapi.Description("Miabi's anonymous daily report: per public template, how many installs exist and how many were ever made, under a hashed installation ID. A template's counts are published once three installations that reported on at least two days list it. Answers 204; 503 when this server keeps no usage database or cannot reach it."),
		okapi.Tag("telemetry"),
		okapi.DocRequestBody(&usage.Report{}),
		okapi.DocResponse(http.StatusNoContent, nil),
		okapi.DocResponse(http.StatusBadRequest, &ErrorResponse{}),
		okapi.DocResponse(http.StatusTooManyRequests, &ErrorResponse{}),
		okapi.DocResponse(http.StatusServiceUnavailable, &ErrorResponse{}),
	)
}

func (h *Handlers) ReportUsage(c *okapi.Context) error {
	if h.usage == nil {
		return fail(c, http.StatusServiceUnavailable, "USAGE_DISABLED", "this marketplace does not collect usage")
	}
	data, err := io.ReadAll(io.LimitReader(c.Request().Body, usage.MaxBodyBytes+1))
	if err != nil {
		return fail(c, http.StatusBadRequest, "BAD_REQUEST", "could not read the report")
	}
	if len(data) > usage.MaxBodyBytes {
		return fail(c, http.StatusRequestEntityTooLarge, "TOO_LARGE", "the report is too large")
	}
	var r usage.Report
	if err := json.Unmarshal(data, &r); err != nil {
		return fail(c, http.StatusBadRequest, "BAD_REQUEST", "the report is not valid JSON")
	}
	switch err := h.usage.Accept(c.Request().Context(), c.RealIP(), r); {
	case errors.Is(err, usage.ErrRateLimited):
		return fail(c, http.StatusTooManyRequests, "RATE_LIMITED", err.Error())
	case errors.Is(err, usage.ErrInvalidReport):
		return fail(c, http.StatusBadRequest, "INVALID_REPORT", err.Error())
	case err != nil:
		logger.Error("usage report not stored", "error", err)
		return fail(c, http.StatusServiceUnavailable, "USAGE_UNAVAILABLE", "the report could not be stored")
	}
	return c.String(http.StatusNoContent, "")
}
