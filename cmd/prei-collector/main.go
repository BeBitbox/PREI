// Command prei-collector reads the anti-virus status of this device for PREI.
//
// Milestone 1 only supports "status" (show the report, send nothing) and
// "version". See docs/ARCHITECTURE.md §3 for the full command set.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/BeBitbox/PREI/internal/collector/detect"
	"github.com/BeBitbox/PREI/internal/collector/report"
)

// version is set at build time: -ldflags "-X main.version=0.1.0".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "status":
		return cmdStatus(args[1:], stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, "prei-collector", version)
		return 0
	case "help", "--help", "-h":
		usage(stdout)
		return 0
	case "enroll", "run", "install", "uninstall":
		fmt.Fprintf(stderr, "'%s' is nog niet beschikbaar in deze versie.\n", args[0])
		return 2
	default:
		fmt.Fprintf(stderr, "Onbekend commando '%s'.\n\n", args[0])
		usage(stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `PREI collector: leest de anti-virus-status van dit toestel.

Gebruik:
  prei-collector status [--json]   Toon het rapport (er wordt niets verstuurd)
  prei-collector version           Toon de versie

Opties voor status:
  --json   Toon enkel het rapport als JSON
`)
}

func cmdStatus(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonOnly := fs.Bool("json", false, "toon enkel het rapport als JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	r := detect.Collect(context.Background(), version)
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		fmt.Fprintln(stderr, "Fout bij het opbouwen van het rapport:", err)
		return 1
	}
	if *jsonOnly {
		fmt.Fprintln(stdout, string(b))
		return 0
	}
	fmt.Fprint(stdout, summary(r))
	fmt.Fprintln(stdout, "\nDit rapport zou naar PREI verstuurd worden (er is niets verstuurd):")
	fmt.Fprintln(stdout, string(b))
	return 0
}

// summary renders a short, human-readable overview in Dutch.
func summary(r report.Report) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "Toestel:      %s\n", r.Hostname)
	fmt.Fprintf(&sb, "Systeem:      %s %s\n", firstNonEmpty(r.OS.Name, r.OS.Family), r.OS.Version)
	if len(r.AVProducts) == 0 {
		sb.WriteString("Anti-virus:   geen gedetecteerd\n")
		sb.WriteString("              Je kunt bewijs handmatig opladen in PREI.\n")
	}
	for i, p := range r.AVProducts {
		label := "Anti-virus:"
		if i > 0 {
			label = ""
		}
		fmt.Fprintf(&sb, "%-13s %s (%s)\n", label, p.Name, describe(p))
	}
	if pp := r.PlatformProtections; pp != nil {
		if pp.TamperProtection != nil {
			fmt.Fprintf(&sb, "Tamper protection: %s\n", onOff(*pp.TamperProtection))
		}
		if pp.Gatekeeper != nil {
			fmt.Fprintf(&sb, "Gatekeeper:   %s\n", onOff(*pp.Gatekeeper))
		}
		if pp.SIP != nil {
			fmt.Fprintf(&sb, "SIP:          %s\n", onOff(*pp.SIP))
		}
	}
	for _, w := range r.Warnings {
		fmt.Fprintf(&sb, "Let op:       %s\n", w)
	}
	return sb.String()
}

func describe(p report.AVProduct) string {
	var parts []string
	if p.Enabled != nil {
		parts = append(parts, onOff(*p.Enabled))
	}
	if p.RealtimeProtection != nil {
		parts = append(parts, "real-time "+onOff(*p.RealtimeProtection))
	}
	if p.UpToDate != nil {
		if *p.UpToDate {
			parts = append(parts, "up-to-date")
		} else {
			parts = append(parts, "NIET up-to-date")
		}
	}
	if p.SignatureUpdatedAt != nil {
		parts = append(parts, "definities van "+p.SignatureUpdatedAt.Local().Format("2006-01-02"))
	}
	if p.ThreatsDetected != nil {
		parts = append(parts, fmt.Sprintf("%d detecties (%d dagen)", *p.ThreatsDetected, report.ThreatWindowDays))
	}
	if len(parts) == 0 {
		return "status onbekend"
	}
	return strings.Join(parts, ", ")
}

func onOff(b bool) string {
	if b {
		return "aan"
	}
	return "uit"
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}
