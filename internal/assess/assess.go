// Package assess turns a collector report into a verdict that a
// non-technical employee can understand, in Dutch.
//
// It lives outside the collector so the PREI server can reuse the same
// rules later. The thresholds below are provisional and must be confirmed
// (see docs/ARCHITECTURE.md §12).
package assess

import (
	"fmt"
	"strings"
	"time"

	"github.com/BeBitbox/PREI/internal/collector/report"
)

// Level is the severity of a check or of the overall verdict.
type Level string

const (
	OK      Level = "ok"
	Info    Level = "info"
	Warning Level = "warning"
	Problem Level = "problem"
)

// Provisional limits for the age of anti-virus definitions.
const (
	// XProtect is updated by Apple every few weeks, sometimes less often.
	MaxSignatureAgeXProtect = 90 * 24 * time.Hour
	// Other products normally update daily.
	MaxSignatureAgeDefault = 14 * 24 * time.Hour
)

// Check is one line on the status page.
type Check struct {
	Level  Level  `json:"level"`
	Title  string `json:"title"`
	Detail string `json:"detail,omitempty"`
}

// Result is the overall verdict plus the individual checks.
type Result struct {
	Overall  Level   `json:"overall"`
	Headline string  `json:"headline"`
	Advice   string  `json:"advice,omitempty"`
	Checks   []Check `json:"checks"`
}

// Assess evaluates r at time now.
func Assess(r report.Report, now time.Time) Result {
	res := Result{Checks: []Check{}}
	activeAV := false
	worst := OK

	add := func(c Check) {
		res.Checks = append(res.Checks, c)
		if c.Level == Warning && worst == OK {
			worst = Warning
		}
	}

	for _, p := range r.AVProducts {
		if p.Enabled == nil {
			add(Check{Info, p.Name + ": status onbekend", "We konden niet nagaan of dit programma actief is."})
			continue
		}
		if !*p.Enabled {
			add(Check{Info, p.Name + " is geïnstalleerd, maar niet actief", ""})
			continue
		}
		activeAV = true
		add(Check{OK, p.Name + " is actief", signatureDetail(p)})

		if p.UpToDate != nil && !*p.UpToDate {
			add(Check{Warning, p.Name + " is niet up-to-date", "Start een update van de virusdefinities in " + p.Name + "."})
		} else if p.SignatureUpdatedAt != nil {
			limit := MaxSignatureAgeDefault
			if p.Source == "xprotect" {
				limit = MaxSignatureAgeXProtect
			}
			if age := now.Sub(*p.SignatureUpdatedAt); age > limit {
				detail := fmt.Sprintf("De laatste update is %d dagen oud.", int(age.Hours()/24))
				if p.Source == "xprotect" {
					detail += " Installeer de beschikbare macOS-updates via Systeeminstellingen → Algemeen → Software-update."
				}
				add(Check{Warning, "De virusdefinities van " + p.Name + " zijn verouderd", detail})
			}
		}
		if p.RealtimeProtection != nil && !*p.RealtimeProtection {
			add(Check{Warning, "Real-time bescherming van " + p.Name + " staat uit", "Zet real-time bescherming aan in " + p.Name + "."})
		}
		if p.ThreatsDetected != nil && *p.ThreatsDetected > 0 {
			add(Check{Info, fmt.Sprintf("%s vond %d bedreiging(en) in de laatste %d dagen", p.Name, *p.ThreatsDetected, report.ThreatWindowDays),
				"Dat betekent meestal dat je anti-virus zijn werk doet. Twijfel je, neem dan contact op met IT."})
		}
	}

	if pp := r.PlatformProtections; pp != nil {
		if pp.Gatekeeper != nil {
			if *pp.Gatekeeper {
				add(Check{OK, "Gatekeeper staat aan", "macOS controleert apps voordat ze openen."})
			} else {
				add(Check{Warning, "Gatekeeper staat uit", "macOS controleert apps niet meer voordat ze openen. Vraag IT om hulp om dit terug aan te zetten."})
			}
		}
		if pp.SIP != nil {
			if *pp.SIP {
				add(Check{OK, "Systeembeveiliging (SIP) staat aan", ""})
			} else {
				add(Check{Warning, "Systeembeveiliging (SIP) staat uit", "Vraag IT om hulp om dit terug aan te zetten."})
			}
		}
		if pp.TamperProtection != nil && !*pp.TamperProtection {
			add(Check{Info, "Manipulatiebeveiliging van Defender staat uit", "Aanbevolen: zet ze aan in Windows-beveiliging → Virus- en bedreigingsbeveiliging."})
		}
	}

	if len(r.Warnings) > 0 {
		add(Check{Info, "Niet alles kon gecontroleerd worden", strings.Join(r.Warnings, "; ")})
	}

	switch {
	case !activeAV:
		res.Overall = Problem
		res.Headline = "Geen actieve anti-virus gevonden"
		res.Advice = "Installeer of activeer een anti-virusprogramma. Gebruik je er toch een, laat het dan weten aan IT: dan kun je later handmatig bewijs opladen in PREI."
	case worst == Warning:
		res.Overall = Warning
		res.Headline = "Je toestel heeft aandacht nodig"
		res.Advice = "Je anti-virus is actief, maar niet alles is in orde. Bekijk de punten hieronder."
	default:
		res.Overall = OK
		res.Headline = "Je toestel is in orde"
	}
	return res
}

func signatureDetail(p report.AVProduct) string {
	if p.SignatureUpdatedAt == nil {
		return ""
	}
	return "Virusdefinities bijgewerkt op " + DutchDate(*p.SignatureUpdatedAt) + "."
}

var dutchMonths = [...]string{"januari", "februari", "maart", "april", "mei", "juni",
	"juli", "augustus", "september", "oktober", "november", "december"}

// DutchDate formats t as e.g. "22 oktober 2026" in local time.
func DutchDate(t time.Time) string {
	t = t.Local()
	return fmt.Sprintf("%d %s %d", t.Day(), dutchMonths[t.Month()-1], t.Year())
}
