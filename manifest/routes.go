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
	"net"
	"net/url"
	"regexp"
	"strings"
)

// RouteSpec is best-effort: a host that is empty, not public or outside the workspace's domains is skipped.
type RouteSpec struct {
	// App names the application the route serves; it must declare a port.
	App string `yaml:"app" json:"app"`
	// Host renders to a URL or a bare hostname; only the hostname is kept. It must come from an input.
	Host string `yaml:"host" json:"host"`
	// Port is the container port to route to; empty means the application's first port.
	Port int `yaml:"port,omitempty" json:"port,omitempty"`
	// Path is the literal prefix the route serves, so several apps can share a host; empty means "/".
	Path string `yaml:"path,omitempty" json:"path,omitempty"`
}

var routePathRe = regexp.MustCompile(`^/[A-Za-z0-9._~/-]*$`)

// PathOrRoot returns the path the route serves, "/" when none is declared.
func (r RouteSpec) PathOrRoot() string {
	if r.Path == "" {
		return "/"
	}
	return r.Path
}

func (m *Manifest) validateRoutes() error {
	apps := map[string]AppSpec{}
	for _, a := range m.Applications {
		apps[a.Name] = a
	}
	seen := map[string]bool{}
	for i, r := range m.Routes {
		a, ok := apps[r.App]
		if !ok {
			return fmt.Errorf("routes[%d]: unknown application %q", i, r.App)
		}
		if len(a.Ports) == 0 {
			return fmt.Errorf("routes[%d]: application %q declares no port to route to", i, r.App)
		}
		if r.Port != 0 && !hasPort(a, r.Port) {
			return fmt.Errorf("routes[%d]: application %q does not declare port %d", i, r.App, r.Port)
		}
		// A literal hostname would let a template claim a name the installer never chose.
		if !strings.Contains(r.Host, ".inputs.") {
			return fmt.Errorf("routes[%d]: host must be taken from an input, e.g. \"{{ .inputs.public_url }}\"", i)
		}
		if r.Path != "" && !routePathRe.MatchString(r.Path) {
			return fmt.Errorf("routes[%d]: path %q must start with / and hold only letters, digits and . _ ~ - /", i, r.Path)
		}
		key := r.App + "|" + r.Host + "|" + r.PathOrRoot()
		if seen[key] {
			return fmt.Errorf("routes[%d]: duplicate route for %q on path %s", i, r.App, r.PathOrRoot())
		}
		seen[key] = true
	}
	return nil
}

func hasPort(a AppSpec, port int) bool {
	for _, p := range a.Ports {
		if p.Container == port {
			return true
		}
	}
	return false
}

// RouteHost returns "" for a value naming no public host: empty, localhost, an IP address, or a single label.
func RouteHost(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if !strings.Contains(v, "://") {
		v = "http://" + v
	}
	u, err := url.Parse(v)
	if err != nil {
		return ""
	}
	h := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if h == "" || h == "localhost" || net.ParseIP(h) != nil || !strings.Contains(h, ".") {
		return ""
	}
	return h
}
