package assess

import (
	"testing"
	"time"

	"github.com/BeBitbox/PREI/internal/collector/report"
)

var now = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

func daysAgo(d int) *time.Time {
	t := now.AddDate(0, 0, -d)
	return &t
}

func TestNoAV(t *testing.T) {
	res := Assess(report.Report{AVProducts: []report.AVProduct{}}, now)
	if res.Overall != Problem || res.Advice == "" {
		t.Fatalf("got %+v", res)
	}
}

func TestDisabledProductOnlyIsProblem(t *testing.T) {
	r := report.Report{AVProducts: []report.AVProduct{{Name: "ClamAV", Enabled: report.Bool(false)}}}
	if res := Assess(r, now); res.Overall != Problem {
		t.Fatalf("got %s", res.Overall)
	}
}

func TestDefenderOK(t *testing.T) {
	r := report.Report{
		AVProducts: []report.AVProduct{{
			Name: "Microsoft Defender Antivirus", Source: "wsc+defender",
			Enabled: report.Bool(true), UpToDate: report.Bool(true), RealtimeProtection: report.Bool(true),
			SignatureUpdatedAt: daysAgo(1), ThreatsDetected: report.Int(0),
		}},
		PlatformProtections: &report.PlatformProtections{TamperProtection: report.Bool(true)},
	}
	if res := Assess(r, now); res.Overall != OK {
		t.Fatalf("got %+v", res)
	}
}

func TestPassiveDefenderWithThirdPartyIsOK(t *testing.T) {
	r := report.Report{AVProducts: []report.AVProduct{
		{Name: "Microsoft Defender Antivirus", Enabled: report.Bool(false)},
		{Name: "ESET Security", Enabled: report.Bool(true), UpToDate: report.Bool(true)},
	}}
	if res := Assess(r, now); res.Overall != OK {
		t.Fatalf("got %+v", res)
	}
}

func TestWarnings(t *testing.T) {
	tests := map[string]report.AVProduct{
		"out of date":  {Name: "X", Enabled: report.Bool(true), UpToDate: report.Bool(false)},
		"realtime off": {Name: "X", Enabled: report.Bool(true), RealtimeProtection: report.Bool(false)},
		"old sigs":     {Name: "X", Enabled: report.Bool(true), SignatureUpdatedAt: daysAgo(20)},
		"old xprotect": {Name: "XProtect", Source: "xprotect", Enabled: report.Bool(true), SignatureUpdatedAt: daysAgo(100)},
	}
	for name, p := range tests {
		r := report.Report{AVProducts: []report.AVProduct{p}}
		if res := Assess(r, now); res.Overall != Warning {
			t.Errorf("%s: got %s", name, res.Overall)
		}
	}
}

func TestXProtectWithinLimitIsOK(t *testing.T) {
	r := report.Report{
		AVProducts:          []report.AVProduct{{Name: "XProtect", Source: "xprotect", Enabled: report.Bool(true), SignatureUpdatedAt: daysAgo(48)}},
		PlatformProtections: &report.PlatformProtections{Gatekeeper: report.Bool(true), SIP: report.Bool(true)},
	}
	if res := Assess(r, now); res.Overall != OK {
		t.Fatalf("got %+v", res)
	}
}

func TestSIPOffIsWarning(t *testing.T) {
	r := report.Report{
		AVProducts:          []report.AVProduct{{Name: "XProtect", Source: "xprotect", Enabled: report.Bool(true)}},
		PlatformProtections: &report.PlatformProtections{Gatekeeper: report.Bool(true), SIP: report.Bool(false)},
	}
	if res := Assess(r, now); res.Overall != Warning {
		t.Fatalf("got %s", res.Overall)
	}
}

func TestInfoDoesNotDowngrade(t *testing.T) {
	r := report.Report{
		AVProducts:          []report.AVProduct{{Name: "X", Enabled: report.Bool(true), ThreatsDetected: report.Int(3)}},
		PlatformProtections: &report.PlatformProtections{TamperProtection: report.Bool(false)},
		Warnings:            []string{"something"},
	}
	if res := Assess(r, now); res.Overall != OK {
		t.Fatalf("got %+v", res)
	}
}

func TestDutchDate(t *testing.T) {
	if got := DutchDate(time.Date(2026, 10, 22, 12, 0, 0, 0, time.Local)); got != "22 oktober 2026" {
		t.Errorf("got %q", got)
	}
}
