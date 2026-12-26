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
	"fmt"
	"slices"
	"strings"

	"github.com/robfig/cron/v3"
)

const (
	RunBeforeRelease = "beforeRelease"
	RunOnRelease     = "onRelease"
)

// A deploy waits at most this long for every attempt of a beforeRelease job.
const beforeReleaseBudgetSecs = 30 * 60

const maxJobBackoff = 10

// JobSpec is a command run in an application's context, on a schedule or around each release.
type JobSpec struct {
	Name string `yaml:"name" json:"name"`
	App  string `yaml:"app" json:"app"`
	// Image omitted runs the application's own image.
	Image      string   `yaml:"image,omitempty" json:"image,omitempty"`
	Tag        string   `yaml:"tag,omitempty" json:"tag,omitempty"`
	Command    []string `yaml:"command" json:"command"`
	Entrypoint []string `yaml:"entrypoint,omitempty" json:"entrypoint,omitempty"`
	// Schedule is a 5-field cron expression in UTC; exactly one of Schedule and RunPolicy is set.
	Schedule          string            `yaml:"schedule,omitempty" json:"schedule,omitempty"`
	RunPolicy         string            `yaml:"runPolicy,omitempty" json:"runPolicy,omitempty"`
	ConcurrencyPolicy string            `yaml:"concurrencyPolicy,omitempty" json:"concurrencyPolicy,omitempty"`
	TimeoutSeconds    int               `yaml:"timeoutSeconds,omitempty" json:"timeoutSeconds,omitempty"`
	BackoffLimit      int               `yaml:"backoffLimit,omitempty" json:"backoffLimit,omitempty"`
	HistoryLimit      int               `yaml:"historyLimit,omitempty" json:"historyLimit,omitempty"`
	Env               map[string]string `yaml:"env,omitempty" json:"env,omitempty"`
	SecretEnv         []string          `yaml:"secretEnv,omitempty" json:"secretEnv,omitempty"`
	// InheritEnv false runs without the application's and stack's variables; omitted is true.
	InheritEnv *bool      `yaml:"inheritEnv,omitempty" json:"inheritEnv,omitempty"`
	When       *Condition `yaml:"when,omitempty" json:"when,omitempty"`
}

func (j *JobSpec) Scheduled() bool { return j.Schedule != "" }

func (m *Manifest) validateJobs() error {
	apps := map[string]bool{}
	for _, a := range m.Applications {
		apps[a.Name] = true
	}
	seen := map[string]bool{}
	for i := range m.Jobs {
		j := &m.Jobs[i]
		if !nameRe.MatchString(j.Name) {
			return fmt.Errorf("job name %q must match %s", j.Name, nameRe)
		}
		if seen[j.Name] {
			return fmt.Errorf("duplicate job name %q", j.Name)
		}
		seen[j.Name] = true
		if !apps[j.App] {
			return fmt.Errorf("job %q: app %q is not an application of this template", j.Name, j.App)
		}
		if err := j.validate(); err != nil {
			return fmt.Errorf("job %q: %w", j.Name, err)
		}
	}
	return nil
}

func (j *JobSpec) validate() error {
	if !slices.ContainsFunc(j.Command, func(a string) bool { return strings.TrimSpace(a) != "" }) {
		return fmt.Errorf("command is required")
	}
	if j.Tag != "" && strings.TrimSpace(j.Image) == "" {
		return fmt.Errorf("tag is only valid with image")
	}
	if j.TimeoutSeconds < 0 || j.HistoryLimit < 0 {
		return fmt.Errorf("timeoutSeconds and historyLimit must not be negative")
	}
	if (j.Schedule == "") == (j.RunPolicy == "") {
		return fmt.Errorf("set exactly one of schedule or runPolicy")
	}
	if j.Scheduled() {
		if _, err := cron.ParseStandard(j.Schedule); err != nil {
			return fmt.Errorf("invalid schedule %q: %w", j.Schedule, err)
		}
		if j.BackoffLimit != 0 {
			return fmt.Errorf("backoffLimit only applies to a job with a runPolicy")
		}
		switch j.ConcurrencyPolicy {
		case "", "allow", "forbid", "replace":
		default:
			return fmt.Errorf("concurrencyPolicy must be allow, forbid or replace")
		}
	} else if err := j.validateRunPolicy(); err != nil {
		return err
	}
	for k := range j.Env {
		if strings.TrimSpace(k) == "" || strings.ContainsAny(k, "= \t\r\n") {
			return fmt.Errorf("env key %q is not a valid variable name", k)
		}
	}
	for _, k := range j.SecretEnv {
		if _, ok := j.Env[k]; !ok {
			return fmt.Errorf("secretEnv %q is not declared in env", k)
		}
	}
	return nil
}

func (j *JobSpec) validateRunPolicy() error {
	if j.RunPolicy != RunBeforeRelease && j.RunPolicy != RunOnRelease {
		return fmt.Errorf("runPolicy must be %s or %s", RunBeforeRelease, RunOnRelease)
	}
	if j.ConcurrencyPolicy != "" {
		return fmt.Errorf("concurrencyPolicy only applies to a job with a schedule")
	}
	if j.BackoffLimit < 0 || j.BackoffLimit > maxJobBackoff {
		return fmt.Errorf("backoffLimit must be between 0 and %d", maxJobBackoff)
	}
	if j.RunPolicy != RunBeforeRelease {
		return nil
	}
	if j.TimeoutSeconds == 0 {
		return fmt.Errorf("runPolicy %s needs timeoutSeconds, since the deploy waits for it", RunBeforeRelease)
	}
	if j.TimeoutSeconds > beforeReleaseBudgetSecs/(j.BackoffLimit+1) {
		return fmt.Errorf("timeoutSeconds × (backoffLimit + 1) must not exceed %d seconds, the time a deploy can wait", beforeReleaseBudgetSecs)
	}
	return nil
}
