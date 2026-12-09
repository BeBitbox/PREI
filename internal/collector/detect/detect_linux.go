//go:build linux

package detect

import (
	"context"
	"os"
	"strings"

	"github.com/BeBitbox/PREI/internal/collector/report"
)

func collectPlatform(ctx context.Context, r *report.Report) {
	r.OS = linuxOSInfo()

	if p, ok := detectClamAV(ctx); ok {
		r.AVProducts = append(r.AVProducts, p)
	}
	r.AVProducts = append(r.AVProducts, detectByRules(ctx, linuxRules)...)
}

func linuxOSInfo() report.OSInfo {
	info := report.OSInfo{Family: "linux"}
	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		m := parseOSRelease(string(b))
		info.Name = m["PRETTY_NAME"]
		if info.Name == "" {
			info.Name = m["NAME"]
		}
		info.Version = m["VERSION_ID"]
	}
	if info.Version == "" {
		if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
			info.Version = strings.TrimSpace(string(b))
		}
	}
	return info
}

// ClamAV unit names differ per distribution.
var (
	clamDaemonUnits    = []string{"clamav-daemon.service", "clamd@scan.service", "clamd.service"}
	clamFreshclamUnits = []string{"clamav-freshclam.service", "freshclam.service"}
	clamOnAccessUnits  = []string{"clamav-clamonacc.service", "clamonacc.service"}
)

func detectClamAV(ctx context.Context) (report.AVProduct, bool) {
	var out string
	var err error
	switch {
	case commandExists("clamscan"):
		out, err = run(ctx, "clamscan", "--version")
	case commandExists("freshclam"):
		out, err = run(ctx, "freshclam", "--version")
	default:
		return report.AVProduct{}, false
	}

	p := report.AVProduct{Name: "ClamAV", Source: "rule"}
	if err == nil {
		if v, ok := parseClamVersion(out); ok {
			p.Name = "ClamAV " + v.Engine
			p.SignatureVersion = v.SignatureVersion
			p.SignatureUpdatedAt = report.Time(v.SignatureDate)
		}
	}
	// Without the daemon or on-access scanning, ClamAV only scans on demand.
	// The process checks cover systems without systemd.
	p.Enabled = report.Bool(anyUnitActive(ctx, clamDaemonUnits) || anyUnitActive(ctx, clamFreshclamUnits) ||
		processRunning(ctx, "clamd") || processRunning(ctx, "freshclam"))
	p.RealtimeProtection = report.Bool(anyUnitActive(ctx, clamOnAccessUnits) || processRunning(ctx, "clamonacc"))
	return p, true
}

func anyUnitActive(ctx context.Context, units []string) bool {
	if len(units) == 0 || !commandExists("systemctl") {
		return false
	}
	for _, u := range units {
		out, _ := run(ctx, "systemctl", "is-active", u)
		if out == "active" {
			return true
		}
	}
	return false
}

func anyUnitLoaded(ctx context.Context, units []string) bool {
	if len(units) == 0 || !commandExists("systemctl") {
		return false
	}
	for _, u := range units {
		out, _ := run(ctx, "systemctl", "show", "-p", "LoadState", "--value", u)
		if out == "loaded" {
			return true
		}
	}
	return false
}
