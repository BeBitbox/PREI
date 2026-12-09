# PREI — Architectuur

> **Status:** voorstel. Mijlpaal 1 (§11) is goedgekeurd en geïmplementeerd; de rest is nog niet goedgekeurd.
> Dit document werkt eerst de **lokale verzameling van gegevens** uit: de *collector*, het geplande script uit [SCOPE §7](SCOPE.md#7-beslissingen).
> De server-kant (AWS, database, web-UI) beschrijven we hier alleen voor zover de collector ervan afhangt. Die wordt in een volgende stap uitgewerkt.

---

## 1. Overzicht

```
 Toestel van medewerker                          AWS
┌──────────────────────────────┐          ┌───────────────────────┐
│ Planner van het OS           │          │                       │
│ (Task Scheduler / launchd /  │          │   PREI API (Go)       │
│  systemd user timer)         │          │   ├─ /enroll          │
│         │ dagelijks          │  HTTPS   │   └─ /reports         │
│         ▼                    │ ───────► │                       │
│ prei-collector (Go-binary)   │ getekend │   Database + web-UI   │
│  ├─ detector per OS          │ rapport  │   (Entra ID login)    │
│  ├─ rapport opbouwen         │          │                       │
│  └─ ondertekenen & versturen │          └───────────────────────┘
│                              │
│ Sleutel in OS-sleutelhanger  │
└──────────────────────────────┘
```

**Kernidee:** één Go-codebase levert één binary per OS (Windows, macOS, Linux). Die binary leest **alleen** de anti-virus-status uit en stuurt een klein, ondertekend JSON-rapport naar PREI.

## 2. Ontwerpprincipes

1. **Dataminimalisatie:** de collector verzamelt alleen wat in §6 (rapportformaat) staat. Hij leest geen bestanden, gebruikersdata, locatie of geïnstalleerde software, op de AV-detectie na.
2. **Transparantie:** de medewerker kan altijd zien wat er verstuurd wordt (`prei-collector status` toont het exacte rapport zonder het te versturen).
3. **Geen admin-rechten nodig:** installatie en uitvoering gebeuren in de context van de gebruiker. Dat past bij BYOD: het blijft het toestel van de medewerker.
4. **Alleen uitgaand verkeer:** de collector maakt enkel HTTPS-verbindingen naar de PREI API. Er luistert niets op het toestel.
5. **Eenvoudig te verwijderen:** `prei-collector uninstall` verwijdert de planning, de sleutel en de lokale bestanden.

## 3. De collector: commando's

| Commando | Wat doet het? |
|---|---|
| `prei-collector` (zonder argumenten, bv. dubbelklik) of `prei-collector ui` | Opent een **lokale statuspagina** in de browser (zie §3.1). |
| `prei-collector enroll <code>` | Koppelt het toestel aan de medewerker met een eenmalige code uit de PREI-webinterface (zie §7). |
| `prei-collector status` | Verzamelt de AV-status en **toont** het rapport, zonder iets te versturen. |
| `prei-collector run` | Verzamelt de AV-status en **verstuurt** het rapport. Dit is wat de planner uitvoert. |
| `prei-collector install` | Registreert een dagelijkse taak in de planner van het OS. |
| `prei-collector uninstall` | Verwijdert de taak, de sleutel en de lokale configuratie, en meldt het toestel af bij PREI. |
| `prei-collector version` | Toont de versie. |

### 3.1 Lokale statuspagina

Voor medewerkers zonder technische achtergrond, vooral tijdens de testfase. In de echte uitrol toont de PREI-webportal de status.

- Een dubbelklik op de collector start een kleine webserver op `127.0.0.1` (willekeurige poort) en opent de browser.
- De pagina toont een beoordeling in gewone taal: **in orde** (groen), **aandacht nodig** (oranje) of **geen actieve anti-virus** (rood). Daaronder staan de afzonderlijke controles met uitleg, een knop "Kopieer rapport" en het technische rapport.
- **Beveiliging:** de server luistert enkel op loopback, de URL bevat een willekeurig token, en verzoeken met een vreemde `Host`-header worden geweigerd (bescherming tegen DNS-rebinding). Er wordt niets verstuurd.
- De server stopt vanzelf 3 minuten nadat de pagina gesloten is (de pagina stuurt elke 10 seconden een signaal), of na 5 minuten als de pagina nooit geopend werd.
- De beoordelingsregels staan in `internal/assess`, los van de collector, zodat de server ze later kan hergebruiken.

**Voorlopige drempels** (te bevestigen, zie §12 vraag F):
- Virusdefinities ouder dan **14 dagen** → aandacht nodig. Voor XProtect is dat **90 dagen**, omdat Apple minder vaak updates uitbrengt.
- Real-time bescherming uit, of het product meldt zelf "niet up-to-date" → aandacht nodig.
- Gatekeeper of SIP uit → aandacht nodig.
- Manipulatiebeveiliging van Defender uit, of gevonden bedreigingen → enkel ter info.

## 4. Detectie per besturingssysteem

Elke detector levert dezelfde gegevensstructuur op (§6). In de code komt dit neer op één `Detector`-interface met een implementatie per OS, gekozen via Go build tags (`detect_windows.go`, `detect_darwin.go`, `detect_linux.go`).

### 4.1 Windows

| Bron | Wat levert het? | Hoe? |
|---|---|---|
| **Windows Security Center** (WSC) | Welke AV-producten geregistreerd zijn, en per product of het *actief* en *up-to-date* is. Werkt voor Defender **en** AV van derden (Norton, ESET, ...). | WMI: namespace `root\SecurityCenter2`, klasse `AntiVirusProduct` (`displayName`, `productState`) |
| **Microsoft Defender** (als Defender de actieve AV is) | Real-time bescherming aan/uit, signatuurversie en -datum, tijdstip van de laatste snelle en volledige scan, tamper protection | WMI: namespace `root\Microsoft\Windows\Defender`, klasse `MSFT_MpComputerStatus`. Dit is dezelfde bron als `Get-MpComputerStatus`, maar dan zonder PowerShell. |
| **Defender-detecties** (optioneel) | Aantal gevonden bedreigingen in de laatste 90 dagen (zelfde termijn als de geldigheid van bewijs). Enkel het tijdstip wordt gelezen, geen namen of paden. | WMI-klasse `MSFT_MpThreatDetection` |

Aandachtspunten:
- `productState` is een bitmasker dat **niet officieel gedocumenteerd** is. De gangbare interpretatie (de byte voor "aan/uit" en de byte voor "up-to-date") moet getest worden met Defender en minstens één AV van derden.
- WSC bestaat enkel op client-edities van Windows (10/11), niet op Windows Server. Dat volstaat voor BYOD.
- Als Defender in *passive mode* staat (`AMRunningMode`), is een AV van derden actief. Dan gebruiken we WSC als bron.
- **Te verifiëren:** of `MSFT_MpThreatDetection` leesbaar is zonder admin-rechten. Lukt dat niet, dan laten we detecties weg voor Windows of maken we ze optioneel.
- Go-bibliotheek: `github.com/yusufpapurcu/wmi`.

### 4.2 macOS

macOS heeft **geen** centrale registratie van AV-producten zoals Windows Security Center.

| Bron | Wat levert het? | Hoe? |
|---|---|---|
| **XProtect** (ingebouwd, altijd actief) | Versie en datum van de definities | `Info.plist` in `/Library/Apple/System/Library/CoreServices/XProtect.bundle`. Op macOS 15+ ook via het commando `xprotect version`. |
| **Gatekeeper** en **SIP** | Of de ingebouwde beschermingen niet uitgeschakeld zijn | `spctl --status`, `csrutil status` |
| **AV van derden** | Of een bekend product geïnstalleerd is en draait | Een lijst van bekende producten met per product een detectieregel (app-pad, launchd-service of proces). Begin met de producten die in de organisatie effectief gebruikt worden. |

Aandachtspunten:
- Omdat elke actieve AV telt (SCOPE §7, beslissing 6), volstaat XProtect, op voorwaarde dat de definities recent zijn en Gatekeeper en SIP aan staan.
- **Scanresultaten** van XProtect zijn niet eenvoudig betrouwbaar op te vragen. Voor macOS rapporteren we dus alleen de status en de datum van de definities. Wie scanresultaten wil aanleveren, gebruikt de handmatige upload.

### 4.3 Linux

Linux heeft **geen** standaard-AV en geen centrale registratie. We detecteren bekende producten.

| Product | Detectie |
|---|---|
| **ClamAV** | Service actief (`clamav-daemon` en/of `clamav-freshclam`). `freshclam --version` toont de versie en datum van de signatuurdatabase. |
| **Andere** (bv. Sophos, ESET, CrowdStrike Falcon, ...) | Per product een detectieregel (systemd-service en/of proces). We voegen een product toe zodra het in de organisatie gebruikt wordt. |

Aandachtspunten:
- Het serienummer van het toestel (`/sys/class/dmi/id/product_serial`) is enkel leesbaar met root. Daarom gebruiken we geen serienummer als identificatie (zie §7).
- Wordt er geen bekend product gevonden, dan meldt het rapport `geen AV gedetecteerd`. De medewerker kan dan handmatig bewijs opladen.

## 5. Planning

| OS | Mechanisme (gebruikerscontext, geen admin) | Moment |
|---|---|---|
| Windows | Scheduled Task voor de huidige gebruiker | dagelijks, en bij aanmelden |
| macOS | LaunchAgent in `~/Library/LaunchAgents` | dagelijks, en bij aanmelden |
| Linux | systemd user timer, met een crontab-regel als fallback | dagelijks |

Een bewijs is 90 dagen geldig, dus dagelijks rapporteren geeft een ruime marge, ook voor toestellen die weken niet gebruikt worden.
Lukt het versturen niet (offline, server onbereikbaar), dan wordt het rapport lokaal bewaard en de volgende keer opnieuw verstuurd.

## 6. Rapportformaat

Eén JSON-document per run. Het `schema_version`-veld laat toe het formaat later uit te breiden.

```json
{
  "schema_version": 1,
  "device_id": "3f6c2a1e-....",
  "collected_at": "2026-12-09T08:15:00Z",
  "collector_version": "0.1.0",
  "os": { "family": "windows", "name": "Windows 11 Pro", "version": "10.0.26100" },
  "hostname": "LAPTOP-JAN",
  "av_products": [
    {
      "name": "Microsoft Defender Antivirus",
      "source": "wsc+defender",
      "enabled": true,
      "realtime_protection": true,
      "up_to_date": true,
      "signature_version": "1.421.123.0",
      "signature_updated_at": "2026-12-08T22:10:00Z",
      "last_quick_scan_at": "2026-12-08T12:00:00Z",
      "last_full_scan_at": "2026-11-20T09:30:00Z",
      "threats_detected": 0
    }
  ],
  "platform_protections": { "tamper_protection": true }
}
```

Velden die niet beschikbaar zijn op een OS, worden weggelaten in plaats van ingevuld met een gok.
Lukt een detectiestap niet, dan staat dat in `warnings`, zodat "onbekend" niet verward wordt met "uit".
`up_to_date` wordt enkel ingevuld als het OS dat zelf rapporteert (Windows Security Center). Voor de andere platformen beoordeelt de server de datum van de definities.
**Nooit** in het rapport: bestandspaden van detecties, gebruikersnamen (de koppeling met de medewerker gebeurt via `device_id`), lijsten van geïnstalleerde software en netwerkgegevens.

## 7. Registratie en authenticatie van een toestel

1. De medewerker meldt zich aan in de PREI-webinterface (Entra ID) en klikt op **"Toestel toevoegen"**.
2. PREI toont een **eenmalige registratiecode** (kort geldig, bv. 15 minuten).
3. De medewerker voert `prei-collector enroll <code>` uit, en daarna `prei-collector install`.
4. De collector maakt lokaal een **Ed25519-sleutelpaar** aan en stuurt de **publieke** sleutel, samen met de code en basisgegevens (OS, hostname), naar `/enroll`.
5. PREI koppelt het toestel aan de medewerker en geeft een `device_id` terug.
6. Elk rapport wordt **ondertekend** met de private sleutel. De handtekening en een tijdstempel staan in een HTTP-header, zodat oude rapporten niet opnieuw ingestuurd kunnen worden. PREI controleert de handtekening met de opgeslagen publieke sleutel.

Waarom een sleutelpaar in plaats van een API-token? De server bewaart dan **geen geheim**: een lek van de database laat niet toe om rapporten te vervalsen.

Opslag van de private sleutel:
- Windows: Credential Manager (DPAPI)
- macOS: Keychain
- Linux: Secret Service (GNOME Keyring/KWallet). Is die er niet, dan een bestand met rechten `0600` in `~/.config/prei/`.

Go-bibliotheek: `github.com/zalando/go-keyring`.

## 8. Wat de collector níét kan garanderen

Het gaat om de privé-toestellen van medewerkers, die er zelf volledige controle over hebben. Iemand met kwade bedoelingen kan het rapport dus vervalsen (bv. de binary aanpassen of de sleutel kopiëren).
PREI is daarom een **systeem van geautomatiseerde zelfverklaring met technisch bewijs**, geen manipulatiebestendige attestatie zoals een echte MDM.
Het is belangrijk om dit **expliciet met de auditor af te stemmen**. Wat PREI wel aantoont:
- welke toestellen er zijn en van wie,
- dat er per toestel aantoonbaar en regelmatig gecontroleerd wordt,
- dat elk rapport aan één geregistreerd toestel gebonden is (handtekening),
- en dat afwijkingen zichtbaar worden in het dashboard.

## 9. Distributie

| OS | Formaat | Aandachtspunt |
|---|---|---|
| Windows | `.exe` (later eventueel `.msi`) | Zonder **Authenticode-codesignering** waarschuwt SmartScreen de gebruiker. Daarvoor is een code signing-certificaat nodig (betalend). |
| macOS | universele binary (Intel + Apple Silicon) | Zonder **Developer ID-ondertekening en notarisatie** blokkeert Gatekeeper de binary. Daarvoor is een Apple Developer-account nodig (betalend). |
| Linux | `.tar.gz`, later eventueel `.deb`/`.rpm` | Geen ondertekening vereist, maar we publiceren wel checksums. |

De binaries worden aangeboden via de PREI-webinterface. Automatische updates vallen buiten de eerste versie: de collector rapporteert zijn versie, zodat PREI verouderde collectors kan tonen.

## 10. Codestructuur (voorstel)

```
cmd/prei-collector/        main, CLI-commando's
internal/collector/
  detect/                  Detector-interface + detect_windows.go, detect_darwin.go, detect_linux.go
  report/                  rapportstructuur (§6) en JSON
  enroll/                  registratie en sleutelbeheer
  transport/               HTTPS-client, ondertekening, wachtrij bij offline
  schedule/                install/uninstall per OS
```

De backend (later) komt in dezelfde repository, zodat het rapportformaat als gedeelde Go-structuur gebruikt kan worden.

## 11. Voorgestelde mijlpalen

1. ✅ **Detectie lokaal:** alleen `prei-collector status`, voor de drie OS'en. Er is nog geen server nodig. Hiermee testen we de detectie op echte toestellen van collega's (Defender, een AV van derden, XProtect, ClamAV).
2. **Registratie en versturen:** `enroll` en `run`, samen met een minimale API die rapporten ontvangt en opslaat.
3. **Planning:** `install` en `uninstall`.
4. **Distributie:** ondertekening en downloadpagina.

## 12. Open vragen voor dit deel

| # | Vraag | Voorstel |
|---|---|---|
| A | Welke AV-producten van derden worden in de organisatie effectief gebruikt (vooral op macOS en Linux)? | Inventariseren voor mijlpaal 1 |
| B | Is er budget voor een Windows code signing-certificaat en een Apple Developer-account? | Ja, anders wordt de installatie voor medewerkers onhandig (waarschuwingen en blokkeringen) |
| C | Hoeveel detail van scanresultaten: alleen het aantal gevonden bedreigingen, of ook de namen van de bedreigingen (nooit bestandspaden)? | Alleen het aantal |
| D | Rapportfrequentie: dagelijks, of ook bij elke aanmelding? | Dagelijks, en bij aanmelden |
| E | Aanvaardt de auditor het model "geautomatiseerde zelfverklaring" (§8)? | Afstemmen voordat we veel bouwen |
| F | Welke drempels gelden voor "aandacht nodig" (§3.1)? | De voorlopige drempels van §3.1 bevestigen |
