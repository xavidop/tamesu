package main

import (
	"context"
	"os"
	"os/exec"
	"strings"

	"github.com/xavidop/tamesu/internal/cli"
	"github.com/xavidop/tamesu/internal/config"
	"github.com/xavidop/tamesu/internal/runner"
	"github.com/xavidop/tamesu/target"
	"github.com/xavidop/tamesu/targets/browser"
)

func init() {
	targetFactories[config.TargetBrowser] = newBrowserTarget
}

// newBrowserTarget maps a suite's browser target onto the browser module's config.
func newBrowserTarget(_ context.Context, spec runner.TargetSpec) (target.Target, error) {
	t := spec.Config
	cfg := browser.Config{URL: t.URL, AllowedDomains: t.AllowedDomains, Headed: spec.Headed}
	if t.Browser != nil {
		cfg.Viewport, cfg.Locale, cfg.Recording, cfg.Engine = t.Browser.Viewport, t.Browser.Locale, t.Browser.Recording, t.Browser.Engine
		if c := t.Browser.CDP; c != nil {
			cfg.CDP = browser.CDP{URL: c.URL, Headers: c.Headers, Context: c.Context}
		}
		for _, m := range t.Browser.Mocks {
			cfg.Mocks = append(cfg.Mocks, browser.Mock{URL: m.URL, Method: m.Method, Status: m.Status, Body: m.Body, Headers: m.Headers, DelayMs: m.DelayMs, Abort: m.Abort})
		}
	}
	if t.Auth != nil {
		cfg.StorageState = t.Auth.StorageState
	}
	return browser.New(spec.Name, cfg), nil
}

// recordBrowser is `tamesu record browser`.
func recordBrowser(ctx context.Context, req cli.RecordRequest) (cli.RecordResult, error) {
	steps, err := browser.Record(ctx, req.URL, browser.RecordOptions{Log: req.Log})
	res := cli.RecordResult{Steps: steps}
	if len(steps) > 0 {
		res.YAML = browser.StepsYAML(steps)
	}
	return res, err
}

// checkChromium is the `tamesu doctor` check for the browser target: a
// Chromium binary is found (no download during doctor) and reports a version.
// A browser target that attaches to a browser that runs already (browser.cdp
// or TAMESU_BROWSER_CDP_URL) needs none.
func checkChromium(ctx context.Context, env cli.DoctorEnv) []cli.DoctorResult {
	used, attached := 0, 0
	everywhere := strings.TrimSpace(os.Getenv(browser.EnvCDPURL)) != ""
	for _, s := range env.Suites {
		for _, t := range s.Targets {
			if t.Type != config.TargetBrowser {
				continue
			}
			if everywhere || (t.Browser != nil && t.Browser.CDP != nil && strings.TrimSpace(t.Browser.CDP.URL) != "") {
				attached++
			} else {
				used++
			}
		}
	}
	path, err := browser.FindChromium(ctx, "", false)
	if err != nil {
		if used == 0 && attached > 0 {
			return []cli.DoctorResult{{Name: "chromium", Status: cli.StatusOK, Detail: "not needed: every browser target attaches to a browser over cdp"}}
		}
		status := cli.StatusWarn
		if used > 0 {
			status = cli.StatusFail
		}
		return []cli.DoctorResult{{Name: "chromium", Status: status, Infra: used > 0, Detail: err.Error() + "; tamesu run downloads Chrome for Testing into ~/.cache/tamesu when needed"}}
	}
	detail := path
	out, verr := exec.CommandContext(ctx, path, "--version").Output()
	if verr == nil && len(out) > 0 {
		detail = strings.TrimSpace(string(out)) + " (" + path + ")"
	}
	switch {
	case used == 0 && attached > 0:
		detail += "; not needed: every browser target attaches to a browser over cdp"
	case used == 0:
		detail += "; no browser target configured"
	}
	return []cli.DoctorResult{{Name: "chromium", Status: cli.StatusOK, Detail: detail}}
}
