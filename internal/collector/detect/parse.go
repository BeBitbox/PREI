package detect

import (
	"bufio"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// wscState is the decoded productState of a Windows Security Center
// AntiVirusProduct.
//
// productState is not officially documented. The widely used interpretation
// reads it as three bytes 0xPPSSDD:
//   - SS (bits 8-15): scanner state, 0x10 or 0x11 = on, 0x00 or 0x01 = off
//     (0x01 = snoozed)
//   - DD (bits 0-7):  definitions, 0x00 = up to date, 0x10 = out of date
//
// Examples: 397568 (0x061100) Defender on and up to date,
// 393472 (0x060100) off, 397584 (0x061110) on but out of date.
type wscState struct {
	Enabled  bool
	UpToDate bool
}

func decodeWSCProductState(state uint32) wscState {
	scanner := (state >> 8) & 0xFF
	defs := state & 0xFF
	return wscState{
		Enabled:  scanner&0x10 != 0,
		UpToDate: defs == 0x00,
	}
}

// parseOSRelease parses /etc/os-release.
func parseOSRelease(content string) map[string]string {
	m := map[string]string{}
	s := bufio.NewScanner(strings.NewReader(content))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		if uq, err := strconv.Unquote(v); err == nil {
			v = uq
		} else {
			v = strings.Trim(v, `"'`)
		}
		m[strings.TrimSpace(k)] = v
	}
	return m
}

// clamVersion is parsed from `freshclam --version` / `clamscan --version`,
// e.g. "ClamAV 1.0.3/27120/Mon Dec  8 08:20:00 2026".
type clamVersion struct {
	Engine           string
	SignatureVersion string
	SignatureDate    time.Time
	HasSignatureInfo bool
}

func parseClamVersion(out string) (clamVersion, bool) {
	out = strings.TrimSpace(out)
	if !strings.HasPrefix(out, "ClamAV ") {
		return clamVersion{}, false
	}
	parts := strings.SplitN(strings.TrimPrefix(out, "ClamAV "), "/", 3)
	v := clamVersion{Engine: strings.TrimSpace(parts[0])}
	if len(parts) == 3 {
		v.SignatureVersion = strings.TrimSpace(parts[1])
		// The date is in local time without zone; treat it as local.
		if t, err := time.ParseInLocation(time.ANSIC, strings.TrimSpace(parts[2]), time.Local); err == nil {
			v.SignatureDate = t
		}
		v.HasSignatureInfo = true
	}
	return v, true
}

// parseSpctlStatus parses `spctl --status` ("assessments enabled").
func parseSpctlStatus(out string) (enabled bool, ok bool) {
	out = strings.ToLower(strings.TrimSpace(out))
	switch {
	case strings.Contains(out, "assessments enabled"):
		return true, true
	case strings.Contains(out, "assessments disabled"):
		return false, true
	}
	return false, false
}

// parseCsrutilStatus parses `csrutil status`
// ("System Integrity Protection status: enabled.").
func parseCsrutilStatus(out string) (enabled bool, ok bool) {
	out = strings.ToLower(out)
	_, rest, found := strings.Cut(out, "system integrity protection status:")
	if !found {
		return false, false
	}
	rest = strings.TrimSpace(rest)
	switch {
	case strings.HasPrefix(rest, "enabled"):
		return true, true
	case strings.HasPrefix(rest, "disabled"):
		return false, true
	}
	// e.g. "unknown (Custom Configuration)": partially disabled.
	return false, true
}

// parseSwVers parses `sw_vers` output.
func parseSwVers(out string) (name, version string) {
	s := bufio.NewScanner(strings.NewReader(out))
	for s.Scan() {
		k, v, ok := strings.Cut(s.Text(), ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "ProductName":
			name = strings.TrimSpace(v)
		case "ProductVersion":
			version = strings.TrimSpace(v)
		}
	}
	return name, version
}

var plistVersionRe = regexp.MustCompile(`<key>CFBundleShortVersionString</key>\s*<string>([^<]+)</string>`)

// parsePlistShortVersion extracts CFBundleShortVersionString from an XML plist.
func parsePlistShortVersion(content string) (string, bool) {
	m := plistVersionRe.FindStringSubmatch(content)
	if m == nil {
		return "", false
	}
	return strings.TrimSpace(m[1]), true
}

// compareNumericVersions compares dotted numeric versions ("5272" vs
// "5271.1"). Non-numeric parts compare as 0.
func compareNumericVersions(a, b string) int {
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(as) || i < len(bs); i++ {
		var x, y int
		if i < len(as) {
			x, _ = strconv.Atoi(as[i])
		}
		if i < len(bs) {
			y, _ = strconv.Atoi(bs[i])
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}
