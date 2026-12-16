// Package tailscale runs the parts of the tailscale CLI that tailshare needs: the device's state
// and name, and tailscale serve on a port.
package tailscale

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Where the CLI is looked for when tailscale is not on PATH: the macOS app, and the Windows installer.
// Variables, so a test build can move them (go build -ldflags "-X ...").
var (
	MacApp      = "/Applications/Tailscale.app/Contents/MacOS/Tailscale"
	WindowsPath = `C:\Program Files\Tailscale\tailscale.exe`
)

var ErrNotFound = errors.New("tailscale not found")

// CLI is the tailscale command.
type CLI struct{ Path string }

// Find looks for tailscale on PATH, then where the macOS app or the Windows installer puts it.
func Find() (CLI, error) {
	if path, err := exec.LookPath("tailscale"); err == nil {
		return CLI{path}, nil
	}
	fallback := map[string]string{"darwin": MacApp, "windows": WindowsPath}[runtime.GOOS]
	if fallback != "" {
		if path, err := exec.LookPath(fallback); err == nil {
			return CLI{path}, nil
		}
	}
	return CLI{}, ErrNotFound
}

// Status is what tailscale says about this device.
type Status struct {
	State string // Running when connected; Stopped when switched off, NeedsLogin, ...; empty when tailscale does not answer
	Host  string // this device's tailnet name, such as host.tailnet.ts.net
}

func (c CLI) Status() Status {
	out, _ := exec.Command(c.Path, "status", "--json").Output()
	var status struct {
		BackendState string
		Self         struct{ DNSName string }
	}
	if json.Unmarshal(out, &status) != nil {
		return Status{}
	}
	return Status{State: status.BackendState, Host: strings.TrimSuffix(status.Self.DNSName, ".")}
}

// ServeConfig is what tailscale serve does now: what runs in the background (TCP, Web), and what
// each tailscale serve running in the foreground does (Foreground, one config per session).
type ServeConfig struct {
	TCP map[string]json.RawMessage
	Web map[string]struct {
		Handlers map[string]struct{ Proxy string }
	}
	Foreground map[string]ServeConfig
}

func (c CLI) ServeConfig() (ServeConfig, error) {
	var config ServeConfig
	out, err := exec.Command(c.Path, "serve", "status", "--json").Output()
	if err != nil {
		return config, fmt.Errorf("tailscale serve status: %w", err)
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return config, nil
	}
	if err := json.Unmarshal(out, &config); err != nil {
		return config, fmt.Errorf("tailscale serve status: %w", err)
	}
	return config, nil
}

// Uses tells whether tailscale serve uses the port, for anything, in the background or in the foreground.
func (s ServeConfig) Uses(port int) bool {
	if _, ok := s.TCP[strconv.Itoa(port)]; ok {
		return true
	}
	for _, foreground := range s.Foreground {
		if foreground.Uses(port) {
			return true
		}
	}
	return false
}

// Proxy is where the port's / is proxied to in the background config, or "" when it is not.
func (s ServeConfig) Proxy(port int) string {
	for hostPort, web := range s.Web {
		if strings.HasSuffix(hostPort, ":"+strconv.Itoa(port)) {
			return web.Handlers["/"].Proxy
		}
	}
	return ""
}

// ForegroundProxy is where the port's / is proxied to by a tailscale serve running in the foreground,
// or "" when none does.
func (s ServeConfig) ForegroundProxy(port int) string {
	for _, foreground := range s.Foreground {
		if target := foreground.Proxy(port); target != "" {
			return target
		}
	}
	return ""
}

// ServeBackground exposes target (http://127.0.0.1:<port>) on the tailnet, over HTTPS on port, with
// tailscale serve --bg: a config that tailscaled keeps, with no process left running for it (a
// tailscale serve in the foreground grows without bound in memory, in the macOS app at least).
// tailscale serve --bg replaces what the port did without a word, so check that it is free first.
// The error carries what tailscale said.
func (c CLI) ServeBackground(port int, target string) error {
	if err := c.serve("--bg", "--https="+strconv.Itoa(port), target); err != nil {
		return err
	}
	config, err := c.ServeConfig()
	if err != nil {
		return err
	}
	if got := config.Proxy(port); got != target {
		return fmt.Errorf("tailscale serve did not take port %d (it proxies to '%s')", port, got)
	}
	return nil
}

// ServeOff turns off what tailscale serve does in the background on port.
func (c CLI) ServeOff(port int) error {
	return c.serve("--https="+strconv.Itoa(port), "off")
}

// What tailscale serve says when another client changed the serve config at the same moment
// (such as another share starting); the change is safe to try again
const busy = "Another client is changing the serve config"

func (c CLI) serve(args ...string) error {
	for attempt := 1; ; attempt++ {
		out, err := exec.Command(c.Path, append([]string{"serve"}, args...)...).CombinedOutput()
		if err == nil {
			return nil
		}
		if strings.Contains(string(out), busy) && attempt < 5 {
			time.Sleep(time.Duration(attempt) * 200 * time.Millisecond)
			continue
		}
		if message := strings.TrimSpace(string(out)); message != "" {
			return errors.New(message)
		}
		return err
	}
}
