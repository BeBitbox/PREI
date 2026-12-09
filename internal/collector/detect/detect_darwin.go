//go:build darwin

package detect

import (
	"context"
	"os"
	"path/filepath"

	"github.com/BeBitbox/PREI/internal/collector/report"
)

func collectPlatform(ctx context.Context, r *report.Report) {
	r.OS = report.OSInfo{Family: "darwin"}
	if out, err := run(ctx, "sw_vers"); err == nil {
		r.OS.Name, r.OS.Version = parseSwVers(out)
	} else {
		r.Warnings = append(r.Warnings, "sw_vers: macOS-versie niet beschikbaar")
	}

	if p, ok := detectXProtect(ctx); ok {
		r.AVProducts = append(r.AVProducts, p)
	} else {
		r.Warnings = append(r.Warnings, "xprotect: definities niet gevonden")
	}
	r.AVProducts = append(r.AVProducts, detectByRules(ctx, darwinRules)...)

	pp := &report.PlatformProtections{}
	if out, err := run(ctx, "spctl", "--status"); err == nil || out != "" {
		// spctl exits non-zero when assessments are disabled.
		if enabled, ok := parseSpctlStatus(out); ok {
			pp.Gatekeeper = report.Bool(enabled)
		}
	}
	if pp.Gatekeeper == nil {
		r.Warnings = append(r.Warnings, "gatekeeper: status niet beschikbaar")
	}
	if out, err := run(ctx, "csrutil", "status"); err == nil {
		if enabled, ok := parseCsrutilStatus(out); ok {
			pp.SIP = report.Bool(enabled)
		}
	}
	if pp.SIP == nil {
		r.Warnings = append(r.Warnings, "sip: status niet beschikbaar")
	}
	r.PlatformProtections = pp
}

// XProtect definitions live in the system bundle; since macOS 15 updates are
// installed in /private/var/protected/xprotect. The newest version wins.
var xprotectBundles = []string{
	"/Library/Apple/System/Library/CoreServices/XProtect.bundle",
	"/private/var/protected/xprotect/XProtect.bundle",
}

func detectXProtect(ctx context.Context) (report.AVProduct, bool) {
	var best report.AVProduct
	found := false
	for _, bundle := range xprotectBundles {
		plist := filepath.Join(bundle, "Contents", "Info.plist")
		st, err := os.Stat(plist)
		if err != nil {
			continue
		}
		version := plistShortVersion(ctx, plist)
		if version == "" {
			continue
		}
		if found && compareNumericVersions(version, best.SignatureVersion) <= 0 {
			continue
		}
		best = report.AVProduct{
			Name:               "XProtect",
			Source:             "xprotect",
			Enabled:            report.Bool(true), // built in, cannot be turned off by the user
			SignatureVersion:   version,
			SignatureUpdatedAt: report.Time(st.ModTime()),
		}
		found = true
	}
	return best, found
}

func plistShortVersion(ctx context.Context, path string) string {
	// plutil also handles binary plists.
	if out, err := run(ctx, "plutil", "-extract", "CFBundleShortVersionString", "raw", "-o", "-", path); err == nil && out != "" {
		return out
	}
	if b, err := os.ReadFile(path); err == nil {
		if v, ok := parsePlistShortVersion(string(b)); ok {
			return v
		}
	}
	return ""
}

// macOS has no systemd.
func anyUnitActive(context.Context, []string) bool { return false }
func anyUnitLoaded(context.Context, []string) bool { return false }
