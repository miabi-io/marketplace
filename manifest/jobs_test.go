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
	"strings"
	"testing"
)

const jobsBase = `apiVersion: miabi.io/v1
kind: Template
metadata: { name: demo, displayName: Demo, version: 1.0.0 }
inputs:
  - { key: extra, type: bool }
applications:
  - { name: web, primary: true, image: web, tag: "1" }
  - { name: worker, image: worker, tag: "1", when: { input: extra } }
jobs:
`

func TestJobsParse(t *testing.T) {
	for name, tc := range map[string]struct{ job, err string }{
		"before release":    {`{ name: a, app: web, command: [x], runPolicy: beforeRelease, timeoutSeconds: 600, backoffLimit: 2 }`, ""},
		"on release":        {`{ name: a, app: web, command: [x], runPolicy: onRelease }`, ""},
		"scheduled":         {`{ name: a, app: web, command: [x], schedule: "0 3 * * *", concurrencyPolicy: forbid, when: { input: extra } }`, ""},
		"own image":         {`{ name: a, app: web, command: [x], schedule: "@daily", image: tool, tag: "2" }`, ""},
		"both triggers":     {`{ name: a, app: web, command: [x], schedule: "@daily", runPolicy: onRelease }`, "exactly one"},
		"no trigger":        {`{ name: a, app: web, command: [x] }`, "exactly one"},
		"bad schedule":      {`{ name: a, app: web, command: [x], schedule: "every day" }`, "invalid schedule"},
		"other policy":      {`{ name: a, app: web, command: [x], runPolicy: once }`, "runPolicy must be"},
		"no timeout":        {`{ name: a, app: web, command: [x], runPolicy: beforeRelease }`, "needs timeoutSeconds"},
		"over budget":       {`{ name: a, app: web, command: [x], runPolicy: beforeRelease, timeoutSeconds: 1000, backoffLimit: 1 }`, "must not exceed"},
		"too many retries":  {`{ name: a, app: web, command: [x], runPolicy: onRelease, backoffLimit: 11 }`, "between 0 and 10"},
		"cron retries":      {`{ name: a, app: web, command: [x], schedule: "@daily", backoffLimit: 1 }`, "backoffLimit only"},
		"policy overlap":    {`{ name: a, app: web, command: [x], runPolicy: onRelease, concurrencyPolicy: forbid }`, "concurrencyPolicy only"},
		"unknown app":       {`{ name: a, app: api, command: [x], runPolicy: onRelease }`, "not an application"},
		"no command":        {`{ name: a, app: web, command: [""], runPolicy: onRelease }`, "command is required"},
		"tag without image": {`{ name: a, app: web, command: [x], runPolicy: onRelease, tag: "2" }`, "only valid with image"},
		"unknown secretEnv": {`{ name: a, app: web, command: [x], runPolicy: onRelease, secretEnv: [B] }`, "not declared"},
		"env reference":     {`{ name: a, app: web, command: [x], runPolicy: onRelease, env: { B: "${{ env.C }}" } }`, "only resolved in config files"},
		"unknown input":     {`{ name: a, app: web, command: [x], runPolicy: onRelease, when: { input: nope } }`, "unknown input"},
		"unknown field":     {`{ name: a, app: web, command: [x], runPolicy: onRelease, registry: r }`, "registry"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Parse([]byte(jobsBase + "  - " + tc.job + "\n"))
			switch {
			case tc.err == "" && err != nil:
				t.Fatal(err)
			case tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)):
				t.Fatalf("err = %v; want %q", err, tc.err)
			}
		})
	}
}

func TestDuplicateJobName(t *testing.T) {
	job := `  - { name: a, app: web, command: [x], runPolicy: onRelease }` + "\n"
	if _, err := Parse([]byte(jobsBase + job + job)); err == nil || !strings.Contains(err.Error(), "duplicate job") {
		t.Fatalf("err = %v", err)
	}
}
