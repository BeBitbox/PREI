//go:build darwin || linux

package detect

import (
	"context"

	"github.com/BeBitbox/PREI/internal/collector/report"
)

func detectByRules(ctx context.Context, rules []productRule) []report.AVProduct {
	var found []report.AVProduct
	for _, rule := range rules {
		installed := false
		for _, p := range rule.Paths {
			if pathExists(p) {
				installed = true
				break
			}
		}
		if !installed {
			installed = anyUnitLoaded(ctx, rule.Units)
		}
		if !installed {
			continue
		}
		enabled := anyUnitActive(ctx, rule.Units)
		for _, proc := range rule.Processes {
			if enabled {
				break
			}
			enabled = processRunning(ctx, proc)
		}
		found = append(found, report.AVProduct{
			Name:    rule.Name,
			Source:  "rule",
			Enabled: report.Bool(enabled),
		})
	}
	return found
}

func processRunning(ctx context.Context, name string) bool {
	if !commandExists("pgrep") {
		return false
	}
	_, err := run(ctx, "pgrep", "-x", name)
	return err == nil
}
