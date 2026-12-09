// Command prei-collector reads the anti-virus status of this device for PREI.
//
// Without arguments (e.g. after a double-click) it opens a local status page
// in the browser. "status" prints the same information in the terminal.
// Nothing is sent yet. See docs/ARCHITECTURE.md §3 for the full command set.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/BeBitbox/PREI/internal/assess"
	"github.com/BeBitbox/PREI/internal/collector/detect"
	"github.com/BeBitbox/PREI/internal/collector/report"
	"github.com/BeBitbox/PREI/internal/collector/ui"
)

// version is set at build time: -ldflags "-X main.version=0.1.0".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		// Double-clicked: show the status page.
		return cmdUI(nil, stdout, stderr)
	}
	switch args[0] {
	case "ui":
		return cmdUI(args[1:], stdout, stderr)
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
  prei-collector                   Open de statuspagina in je browser
  prei-collector ui [--no-browser] Idem; met --no-browser wordt enkel de link getoond
  prei-collector status [--json]   Toon het rapport in de terminal
  prei-collector version           Toon de versie

Er wordt niets verstuurd.

Opties voor status:
  --json   Toon enkel het rapport als JSON
`)
}

func cmdUI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	fs.SetOutput(stderr)
	noBrowser := fs.Bool("no-browser", false, "open de browser niet automatisch")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	err := ui.Serve(ctx, ui.Options{Version: version, OpenBrowser: !*noBrowser, Out: stdout})
	if err != nil {
		fmt.Fprintln(stderr, "Fout:", err)
		return 1
	}
	return 0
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
	verdict := assess.Assess(r, time.Now())
	fmt.Fprintf(&sb, "Beoordeling:  %s\n", verdict.Headline)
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
