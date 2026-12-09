// Package report defines the anti-virus status report that the collector
// produces and (in a later milestone) sends to the PREI API.
//
// Data minimisation is a hard requirement: only fields listed here may ever
// leave the device. Fields that a platform cannot provide are left nil and
// omitted from the JSON instead of being guessed.
package report

import "time"

// SchemaVersion is incremented whenever the report format changes.
const SchemaVersion = 1

// Report is one collector run.
type Report struct {
	SchemaVersion       int                  `json:"schema_version"`
	DeviceID            string               `json:"device_id,omitempty"`
	CollectedAt         time.Time            `json:"collected_at"`
	CollectorVersion    string               `json:"collector_version"`
	OS                  OSInfo               `json:"os"`
	Hostname            string               `json:"hostname"`
	AVProducts          []AVProduct          `json:"av_products"`
	PlatformProtections *PlatformProtections `json:"platform_protections,omitempty"`
	// Warnings lists detection steps that failed, so a missing value can be
	// told apart from a negative one. Messages never contain user data.
	Warnings []string `json:"warnings,omitempty"`
}

// OSInfo identifies the operating system.
type OSInfo struct {
	Family  string `json:"family"` // windows, darwin, linux
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
}

// AVProduct is one detected anti-virus product.
type AVProduct struct {
	Name string `json:"name"`
	// Source says how the product was detected, e.g. "wsc", "wsc+defender",
	// "xprotect", "rule".
	Source             string     `json:"source"`
	Enabled            *bool      `json:"enabled,omitempty"`
	RealtimeProtection *bool      `json:"realtime_protection,omitempty"`
	UpToDate           *bool      `json:"up_to_date,omitempty"`
	SignatureVersion   string     `json:"signature_version,omitempty"`
	SignatureUpdatedAt *time.Time `json:"signature_updated_at,omitempty"`
	LastQuickScanAt    *time.Time `json:"last_quick_scan_at,omitempty"`
	LastFullScanAt     *time.Time `json:"last_full_scan_at,omitempty"`
	// ThreatsDetected is the number of threats detected in the last
	// ThreatWindowDays days. Only a count: never names or file paths.
	ThreatsDetected *int `json:"threats_detected,omitempty"`
}

// ThreatWindowDays matches the 90-day validity of evidence (SCOPE §7).
const ThreatWindowDays = 90

// PlatformProtections are OS-level protections that support the AV status.
type PlatformProtections struct {
	TamperProtection *bool `json:"tamper_protection,omitempty"` // Windows (Defender)
	Gatekeeper       *bool `json:"gatekeeper,omitempty"`        // macOS
	SIP              *bool `json:"sip,omitempty"`               // macOS
}

// Bool returns a pointer to b.
func Bool(b bool) *bool { return &b }

// Int returns a pointer to i.
func Int(i int) *int { return &i }

// Time returns a pointer to t in UTC, or nil for the zero time.
func Time(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}
