//go:build windows

package detect

import (
	"context"
	"strings"
	"time"

	"github.com/yusufpapurcu/wmi"

	"github.com/BeBitbox/PREI/internal/collector/report"
)

func init() {
	// Return nil for pointer fields where WMI has no value (e.g. a scan that
	// never ran), instead of failing the whole query.
	wmi.DefaultClient.PtrNil = true
}

// Windows Security Center (client editions of Windows 10/11 only).
type wscAntiVirusProduct struct {
	DisplayName  string
	ProductState uint32
}

// Subset of MSFT_MpComputerStatus (same source as Get-MpComputerStatus).
type mpComputerStatus struct {
	AMServiceEnabled              *bool
	AntivirusEnabled              *bool
	RealTimeProtectionEnabled     *bool
	IsTamperProtected             *bool
	AMRunningMode                 *string
	AntivirusSignatureVersion     *string
	AntivirusSignatureLastUpdated *time.Time
	QuickScanEndTime              *time.Time
	FullScanEndTime               *time.Time
}

// Only the detection time is read: never threat names or file paths.
type mpThreatDetection struct {
	InitialDetectionTime *time.Time
}

type win32OperatingSystem struct {
	Caption *string
	Version *string
}

const (
	nsSecurityCenter = `root\SecurityCenter2`
	nsDefender       = `root\Microsoft\Windows\Defender`
)

func collectPlatform(_ context.Context, r *report.Report) {
	r.OS = report.OSInfo{Family: "windows"}
	var osInfo []win32OperatingSystem
	if err := wmi.Query("SELECT Caption, Version FROM Win32_OperatingSystem", &osInfo); err == nil && len(osInfo) > 0 {
		r.OS.Name = deref(osInfo[0].Caption)
		r.OS.Version = deref(osInfo[0].Version)
	} else {
		r.Warnings = append(r.Warnings, "win32_operatingsystem: Windows-versie niet beschikbaar")
	}

	var wsc []wscAntiVirusProduct
	wscErr := wmi.QueryNamespace("SELECT displayName, productState FROM AntiVirusProduct", &wsc, nsSecurityCenter)
	if wscErr != nil {
		r.Warnings = append(r.Warnings, "windows security center: niet beschikbaar")
	}

	var mp []mpComputerStatus
	defenderErr := wmi.QueryNamespace("SELECT * FROM MSFT_MpComputerStatus", &mp, nsDefender)
	var defender *mpComputerStatus
	if defenderErr == nil && len(mp) > 0 {
		defender = &mp[0]
	} else {
		r.Warnings = append(r.Warnings, "microsoft defender: status niet beschikbaar")
	}

	defenderMerged := false
	for _, p := range wsc {
		state := decodeWSCProductState(p.ProductState)
		av := report.AVProduct{
			Name:     p.DisplayName,
			Source:   "wsc",
			Enabled:  report.Bool(state.Enabled),
			UpToDate: report.Bool(state.UpToDate),
		}
		if defender != nil && isDefender(p.DisplayName) {
			av.Source = "wsc+defender"
			addDefenderDetails(&av, defender, r)
			defenderMerged = true
		}
		r.AVProducts = append(r.AVProducts, av)
	}
	// Defender is present but WSC did not list it (or WSC is unavailable).
	if defender != nil && !defenderMerged {
		av := report.AVProduct{
			Name:    "Microsoft Defender Antivirus",
			Source:  "defender",
			Enabled: report.Bool(boolOf(defender.AMServiceEnabled) && boolOf(defender.AntivirusEnabled)),
		}
		addDefenderDetails(&av, defender, r)
		r.AVProducts = append(r.AVProducts, av)
	}

	if defender != nil && defender.IsTamperProtected != nil {
		r.PlatformProtections = &report.PlatformProtections{
			TamperProtection: report.Bool(*defender.IsTamperProtected),
		}
	}
}

func addDefenderDetails(av *report.AVProduct, d *mpComputerStatus, r *report.Report) {
	if mode := deref(d.AMRunningMode); mode != "" && !strings.EqualFold(mode, "Normal") {
		// Passive mode / EDR block mode: another AV product is the active one.
		r.Warnings = append(r.Warnings, "microsoft defender: draait in modus '"+mode+"'")
	}
	if d.RealTimeProtectionEnabled != nil {
		av.RealtimeProtection = report.Bool(*d.RealTimeProtectionEnabled)
	}
	av.SignatureVersion = deref(d.AntivirusSignatureVersion)
	av.SignatureUpdatedAt = timePtr(d.AntivirusSignatureLastUpdated)
	av.LastQuickScanAt = timePtr(d.QuickScanEndTime)
	av.LastFullScanAt = timePtr(d.FullScanEndTime)

	var threats []mpThreatDetection
	if err := wmi.QueryNamespace("SELECT InitialDetectionTime FROM MSFT_MpThreatDetection", &threats, nsDefender); err != nil {
		// May require administrator rights (ARCHITECTURE §4.1, to verify).
		r.Warnings = append(r.Warnings, "microsoft defender: detecties niet leesbaar")
		return
	}
	since := time.Now().AddDate(0, 0, -report.ThreatWindowDays)
	n := 0
	for _, t := range threats {
		if t.InitialDetectionTime != nil && t.InitialDetectionTime.After(since) {
			n++
		}
	}
	av.ThreatsDetected = report.Int(n)
}

func isDefender(name string) bool {
	return strings.Contains(strings.ToLower(name), "defender")
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

func boolOf(b *bool) bool { return b != nil && *b }

func timePtr(t *time.Time) *time.Time {
	if t == nil || t.IsZero() || t.Year() < 2000 {
		// WMI reports "never" as a very old date.
		return nil
	}
	return report.Time(*t)
}
