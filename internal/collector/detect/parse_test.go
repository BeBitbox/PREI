package detect

import (
	"testing"
	"time"
)

func TestDecodeWSCProductState(t *testing.T) {
	tests := []struct {
		state            uint32
		enabled, current bool
	}{
		{397568, true, true},   // 0x061100 Defender on, up to date
		{397584, true, false},  // 0x061110 on, out of date
		{393472, false, true},  // 0x060100 off (snoozed), up to date
		{393216, false, true},  // 0x060000 off
		{266240, true, true},   // 0x041000 third-party on, up to date
		{262160, false, false}, // 0x040010 off, out of date
	}
	for _, tt := range tests {
		got := decodeWSCProductState(tt.state)
		if got.Enabled != tt.enabled || got.UpToDate != tt.current {
			t.Errorf("state %d (%#x): got %+v, want enabled=%v upToDate=%v", tt.state, tt.state, got, tt.enabled, tt.current)
		}
	}
}

func TestParseOSRelease(t *testing.T) {
	m := parseOSRelease(`# comment
NAME="Ubuntu"
VERSION_ID="24.04"
PRETTY_NAME="Ubuntu 24.04.1 LTS"
ID=ubuntu
`)
	if m["PRETTY_NAME"] != "Ubuntu 24.04.1 LTS" || m["VERSION_ID"] != "24.04" || m["ID"] != "ubuntu" {
		t.Errorf("unexpected result: %v", m)
	}
}

func TestParseClamVersion(t *testing.T) {
	v, ok := parseClamVersion("ClamAV 1.0.3/27120/Mon Dec  8 08:20:00 2026\n")
	if !ok || v.Engine != "1.0.3" || v.SignatureVersion != "27120" {
		t.Fatalf("got %+v, ok=%v", v, ok)
	}
	want := time.Date(2026, 12, 8, 8, 20, 0, 0, time.Local)
	if !v.SignatureDate.Equal(want) {
		t.Errorf("date: got %v, want %v", v.SignatureDate, want)
	}

	v, ok = parseClamVersion("ClamAV 1.0.3")
	if !ok || v.Engine != "1.0.3" || v.HasSignatureInfo {
		t.Errorf("engine only: got %+v, ok=%v", v, ok)
	}

	if _, ok := parseClamVersion("something else"); ok {
		t.Error("expected no match")
	}
}

func TestParseSpctlStatus(t *testing.T) {
	if e, ok := parseSpctlStatus("assessments enabled\n"); !ok || !e {
		t.Error("enabled")
	}
	if e, ok := parseSpctlStatus("assessments disabled"); !ok || e {
		t.Error("disabled")
	}
	if _, ok := parseSpctlStatus(""); ok {
		t.Error("empty")
	}
}

func TestParseCsrutilStatus(t *testing.T) {
	if e, ok := parseCsrutilStatus("System Integrity Protection status: enabled."); !ok || !e {
		t.Error("enabled")
	}
	if e, ok := parseCsrutilStatus("System Integrity Protection status: disabled."); !ok || e {
		t.Error("disabled")
	}
	if e, ok := parseCsrutilStatus("System Integrity Protection status: unknown (Custom Configuration)."); !ok || e {
		t.Error("custom configuration should count as not fully enabled")
	}
	if _, ok := parseCsrutilStatus("command not found"); ok {
		t.Error("garbage")
	}
}

func TestParseSwVers(t *testing.T) {
	name, ver := parseSwVers("ProductName:\t\tmacOS\nProductVersion:\t\t15.2\nBuildVersion:\t\t24C101\n")
	if name != "macOS" || ver != "15.2" {
		t.Errorf("got %q %q", name, ver)
	}
}

func TestParsePlistShortVersion(t *testing.T) {
	v, ok := parsePlistShortVersion(`<dict>
	<key>CFBundleShortVersionString</key>
	<string>5272</string>
</dict>`)
	if !ok || v != "5272" {
		t.Errorf("got %q, ok=%v", v, ok)
	}
}

func TestCompareNumericVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"5272", "5271", 1},
		{"5271", "5272", -1},
		{"2.10", "2.9", 1},
		{"1.0", "1", 0},
	}
	for _, tt := range tests {
		if got := compareNumericVersions(tt.a, tt.b); got != tt.want {
			t.Errorf("compare(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}
