// Package detect reads the anti-virus status of the local device.
//
// Each operating system has its own implementation (detect_windows.go,
// detect_darwin.go, detect_linux.go), selected by Go build constraints.
// Parsing logic lives in files without build constraints so it can be
// unit-tested on any platform.
package detect

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/BeBitbox/PREI/internal/collector/report"
)

// commandTimeout bounds every external command the collector runs.
const commandTimeout = 15 * time.Second

// Collect builds a report for this device. It never fails as a whole:
// detection steps that go wrong are recorded in Report.Warnings.
func Collect(ctx context.Context, collectorVersion string) report.Report {
	r := report.Report{
		SchemaVersion:    report.SchemaVersion,
		CollectedAt:      time.Now().UTC().Truncate(time.Second),
		CollectorVersion: collectorVersion,
		AVProducts:       []report.AVProduct{},
	}
	if h, err := os.Hostname(); err == nil {
		r.Hostname = h
	} else {
		r.Warnings = append(r.Warnings, "hostname: niet beschikbaar")
	}
	collectPlatform(ctx, &r)
	return r
}

// run executes a command with a timeout and returns its trimmed stdout.
func run(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	return strings.TrimSpace(string(out)), err
}

// commandExists reports whether name is on PATH.
func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// pathExists reports whether p exists.
func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
