# PREI — Architectuur

> **Status:** mijlpaal 1 is geïmplementeerd (§12). De gegevensstroom (§10) is beslist ([SCOPE §7](SCOPE.md#7-beslissingen)); de uitwerking ervan is nog een voorstel.
> §2–§9 beschrijven de *collector* op het toestel, §10 de server-kant: statische pagina, Lambda, S3, Airflow, Snowflake en Tableau.
> De tekeningen staan in [FLOW.md](FLOW.md).

---

## 1. Overzicht

```
 Toestel medewerker                AWS                                    Dataplatform
┌──────────────────┐     ┌────────────────────────────────────┐     ┌──────────────────────┐
│ prei-collector   │────►│ API Gateway ──► Lambda (Go) ──► S3 │────►│ Airflow ──► Snowflake│
│ (dagelijks)      │JSON │                 validatie          │     │              │       │
│                  │     │                                    │     │              ▼       │
│ Browser ─────────┼────►│ Statische pagina (S3 + CloudFront) │     │           Tableau ───┼──► CISO & security
│  upload / download     │  • collector downloaden            │     └──────────────────────┘
└──────────────────┘     │  • bewijs handmatig opladen ──► API│
                         └────────────────────────────────────┘
```

**Kernidee:**
- Eén Go-codebase levert één collector per OS. Die leest **alleen** de anti-virus-status uit en stuurt een klein JSON-rapport naar de **Lambda**.
- Wie de collector niet kan gebruiken, laadt bewijs handmatig op via de **statische pagina**. Ook dat gaat naar de Lambda.
- De Lambda **valideert** en schrijft enkel geldige gegevens als **bestand naar S3**. Vanaf daar laadt **Airflow** alles in **Snowflake**, en **Tableau** toont het aan de CISO en security.
- Er is **geen login** en **geen eigen database of web-applicatie**.

Zie [FLOW.md](FLOW.md) voor de tekeningen.

## 2. Ontwerpprincipes

1. **Dataminimalisatie:** de collector verzamelt alleen wat in §6 (rapportformaat) staat. Hij leest geen bestanden, gebruikersdata, locatie of geïnstalleerde software, op de AV-detectie na.
2. **Transparantie:** de medewerker kan altijd zien wat er verstuurd wordt (`prei-collector status` toont het exacte rapport zonder het te versturen).
3. **Geen admin-rechten nodig:** installatie en uitvoering gebeuren in de context van de gebruiker. Dat past bij BYOD: het blijft het toestel van de medewerker.
4. **Alleen uitgaand verkeer:** de collector maakt enkel HTTPS-verbindingen naar de PREI-API (API Gateway voor de Lambda). Het enige dat op het toestel luistert, is de lokale statuspagina (§3.1), en die enkel op `127.0.0.1` zolang ze open is.
5. **Eenvoudig te verwijderen:** `prei-collector uninstall` verwijdert de planning en de lokale bestanden.

## 3. De collector: commando's

| Commando | Wat doet het? |
|---|---|
| `prei-collector` (zonder argumenten, bv. dubbelklik) of `prei-collector ui` | Opent een **lokale statuspagina** in de browser (zie §3.1). |
| `prei-collector setup` | Vraagt het **e-mailadres** van de medewerker en maakt een willekeurig toestel-ID aan (zie §7). Dit kan ook via de statuspagina. |
| `prei-collector status` | Verzamelt de AV-status en **toont** het rapport, zonder iets te versturen. |
| `prei-collector run` | Verzamelt de AV-status en **verstuurt** het rapport. Dit is wat de planner uitvoert. |
| `prei-collector install` | Registreert een dagelijkse taak in de planner van het OS. |
| `prei-collector uninstall` | Verwijdert de taak en de lokale configuratie. Het toestel verdwijnt uit het dashboard zodra er 90 dagen geen rapport meer binnenkomt. |
| `prei-collector version` | Toont de versie. |

### 3.1 Lokale statuspagina

Voor medewerkers zonder technische achtergrond. PREI heeft geen web-applicatie waar medewerkers hun status kunnen bekijken (Tableau is enkel voor security), dus deze pagina is **de plek waar een medewerker de eigen status ziet**.
Later komen er een veld voor het e-mailadres en een knop "Versturen" bij (mijlpaal 2).

- Een dubbelklik op de collector start een kleine webserver op `127.0.0.1` (willekeurige poort) en opent de browser.
- De pagina toont een beoordeling in gewone taal: **in orde** (groen), **aandacht nodig** (oranje) of **geen actieve anti-virus** (rood). Daaronder staan de afzonderlijke controles met uitleg, een knop "Kopieer rapport" en het technische rapport.
- **Beveiliging:** de server luistert enkel op loopback, de URL bevat een willekeurig token, en verzoeken met een vreemde `Host`-header worden geweigerd (bescherming tegen DNS-rebinding). Er wordt niets verstuurd.
- De server stopt vanzelf 3 minuten nadat de pagina gesloten is (de pagina stuurt elke 10 seconden een signaal), of na 5 minuten als de pagina nooit geopend werd.
- De beoordelingsregels staan in `internal/assess`, los van de collector, zodat de Lambda ze hergebruikt (§10.2). Medewerker en security zien zo dezelfde beoordeling.

**Voorlopige drempels** (te bevestigen, zie §13 vraag F):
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
  "employee_email": "jan.peeters@bedrijf.be",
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
`device_id` is een willekeurig UUID dat de collector bij `setup` aanmaakt. `employee_email` is wat de medewerker zelf opgaf (zie §7). Beide velden zijn nog niet geïmplementeerd: ze komen er in mijlpaal 2, met `schema_version` 2.
**Nooit** in het rapport: bestandspaden van detecties, de gebruikersnaam van het OS-account, lijsten van geïnstalleerde software en netwerkgegevens.

## 7. Identificatie van toestel en medewerker

Er is **geen login en geen authenticatie** ([SCOPE §7](SCOPE.md#7-beslissingen), beslissingen 10 en 11).

1. Bij de eerste start vraagt de collector het **e-mailadres** van de medewerker, via de statuspagina of via `prei-collector setup`.
2. De collector maakt een **willekeurig toestel-ID** (UUID v4) aan.
3. Beide worden lokaal bewaard in een configuratiebestand van de gebruiker (bv. `~/.config/prei/config.json`, of `%APPDATA%\PREI\config.json` op Windows). Er is geen sleutel of geheim.
4. Elk rapport bevat dat e-mailadres en het toestel-ID. Snowflake groepeert de rapporten per toestel-ID en per e-mailadres.

**Gevolgen:**
- Het e-mailadres is **niet geverifieerd**. Een tikfout of een fout adres komt zo in het dashboard terecht. De Lambda aanvaardt daarom enkel adressen van de eigen e-maildomeinen (§10.3). Tableau toont toestellen per e-mailadres, zodat security vreemde gevallen kan opmerken.
- Iemand die het toestel-ID van een ander toestel kent, kan rapporten voor dat toestel insturen. Het toestel-ID is niet geheim, maar staat ook nergens publiek.

## 8. Wat PREI níét kan garanderen

Het gaat om de privé-toestellen van medewerkers, die er zelf volledige controle over hebben. Daarnaast is er geen authenticatie (§7). Een rapport of upload kan dus vervalst worden.
PREI is daarom een **systeem van zelfverklaring met technisch bewijs**, geen manipulatiebestendige attestatie zoals een echte MDM.
Het is belangrijk om dit **expliciet met de auditor af te stemmen** (vraag E). Wat PREI wel aantoont:
- welke toestellen er gemeld worden en door wie,
- dat er per toestel regelmatig gecontroleerd wordt, met de technische details van de anti-virus,
- dat elk ontvangen rapport onveranderd bewaard wordt (S3, §10.4),
- en dat afwijkingen zichtbaar worden in het Tableau-dashboard.

## 9. Distributie

| OS | Formaat | Aandachtspunt |
|---|---|---|
| Windows | `.zip` met `.exe` (later eventueel `.msi`) | Zonder **Authenticode-codesignering** waarschuwt SmartScreen de gebruiker. Daarvoor is een code signing-certificaat nodig (betalend). |
| macOS | `.tar.gz` per architectuur (Intel en Apple Silicon) | Zonder **Developer ID-ondertekening en notarisatie** blokkeert Gatekeeper de binary. Daarvoor is een Apple Developer-account nodig (betalend). |
| Linux | `.tar.gz`, later eventueel `.deb`/`.rpm` | Geen ondertekening vereist, maar we publiceren wel checksums. |

De bestanden worden gebouwd door de release-workflow (GitHub Release bij een `v*`-tag). De **statische PREI-pagina** biedt ze aan om te downloaden (§10.1).
Automatische updates vallen buiten de eerste versie: de collector rapporteert zijn versie, zodat Tableau verouderde collectors kan tonen.

## 10. Server-kant en gegevensstroom

Zie [FLOW.md](FLOW.md) voor de tekeningen.

### 10.1 Statische pagina

- Statische HTML/JS in een privé **S3-bucket**, bereikbaar via **CloudFront** (HTTPS, eigen domeinnaam).
- Inhoud:
  - **Collector downloaden:** met automatische suggestie van het juiste bestand op basis van het OS van de browser.
  - **Bewijs handmatig opladen:** een formulier met e-mailadres, toestelnaam, OS, AV-product en een bestand (screenshot of scanrapport). Het formulier stuurt naar `POST /v1/uploads`.
  - Uitleg over wat PREI verzamelt en waarom (transparantie, GDPR).
- Geen login, geen cookies en geen trackers.
- De download-bestanden worden bij elke release naar dezelfde bucket gekopieerd, zodat medewerkers geen GitHub-toegang nodig hebben.

### 10.2 API en Lambda

- **API Gateway** (HTTP API of REST API) met één **Lambda** in Go (runtime `provided.al2023`, arm64).
- De Lambda hergebruikt de Go-pakketten uit deze repo: `internal/collector/report` voor het formaat en `internal/assess` voor de beoordeling.

| Endpoint | Afzender | Inhoud | Antwoord |
|---|---|---|---|
| `POST /v1/reports` | collector | JSON-rapport (§6) | `202` als geldig, anders `400` met een reden |
| `POST /v1/uploads` | statische pagina | `multipart/form-data`: formuliervelden + één bestand | `202` als geldig, anders `400` met een reden in het Nederlands |

**Validatie** (alles moet slagen, anders wordt er niets opgeslagen):
- **Formaat:** geldige JSON of multipart, gekende `schema_version`, enkel gekende velden, verplichte velden aanwezig.
- **E-mailadres:** geldig formaat, en het domein staat op de lijst van eigen e-maildomeinen (configuratie van de Lambda).
- **Tijdstip:** `collected_at` ligt niet meer dan 1 uur in de toekomst en niet meer dan 7 dagen in het verleden.
- **Grenzen:** rapport ≤ 64 KB, maximaal 10 AV-producten, strings ≤ 256 tekens.
- **Uploads:** één bestand van maximaal **4 MB**, van het type PNG, JPEG of PDF. Het type wordt gecontroleerd **op de inhoud**, niet op de extensie. De limiet van 4 MB komt van de maximale payload van een Lambda (6 MB), na base64-codering door API Gateway.

**Bij een geldig verzoek:**
- Ontvangsttijd, een uniek `submission_id`, de bron (`collector` of `manual`) en de beoordeling uit `internal/assess` worden toegevoegd.
- Het IP-adres wordt **niet** bewaard (dataminimalisatie). Het staat wel tijdelijk in de logs van API Gateway en WAF.
- Er wordt **één bestand per verzoek** naar S3 geschreven (§10.4).

### 10.3 Bescherming van een publiek endpoint

Omdat er geen authenticatie is, moet het endpoint zich zelf beschermen:
- **Throttling** in API Gateway, bv. 10 verzoeken per seconde met een burst van 20 (nog af te stemmen op het aantal medewerkers).
- **AWS WAF** met een *rate-based rule* per IP-adres, bv. maximaal 100 verzoeken per 5 minuten, plus de standaard AWS managed rules.
- **CORS** voor `/v1/uploads` enkel vanaf het domein van de statische pagina. De collector heeft geen CORS nodig.
- **Strenge validatie** (§10.2) en een lijst van toegelaten e-maildomeinen.
- **Bewaking:** een CloudWatch-alarm op een ongewoon aantal verzoeken of `400`-antwoorden.
- Optioneel kunnen we later een eenvoudige gedeelde sleutel in de collector inbouwen. Dat houdt toevallige spam tegen, maar het is geen echte beveiliging, want de sleutel zit in de publiek downloadbare binary.

### 10.4 Opslag op S3

Eén privé **intake-bucket**, versleuteld (SSE-KMS), met versiebeheer en zonder publieke toegang:

```
s3://prei-intake-<omgeving>/
  reports/dt=JJJJ-MM-DD/<submission_id>.json    rapport van de collector + beoordeling
  manual/dt=JJJJ-MM-DD/<submission_id>.json     metadata van een handmatige upload
  evidence/dt=JJJJ-MM-DD/<submission_id>.<ext>  het opgeladen bestand zelf
```

- **Schrijven** mag enkel de Lambda; ze kan niets lezen of verwijderen. **Lezen** mag enkel Airflow, plus security voor de bestanden in `evidence/`.
- **Bewaartermijn:** een S3-lifecycleregel verwijdert alles na **365 dagen** ([SCOPE §7](SCOPE.md#7-beslissingen), beslissing 7).
- Optioneel: **S3 Object Lock** (governance mode, 365 dagen), zodat aantoonbaar is dat niemand rapporten achteraf gewijzigd heeft. Dat is sterk voor de audit trail.

### 10.5 Airflow, Snowflake en Tableau

- **Airflow:** een DAG laadt de nieuwe bestanden, bv. elk uur, met `COPY INTO` vanuit een Snowflake *external stage* op de bucket. `COPY INTO` onthoudt welke bestanden al geladen zijn, dus elk bestand wordt maar één keer ingelezen.
- **Snowflake:**
  - `RAW_REPORTS` en `RAW_MANUAL`: één rij per bestand, met de JSON als `VARIANT` en de S3-sleutel.
  - Views voor Tableau:
    - laatste status per toestel;
    - een toestel is **compliant** als het laatste geldige bewijs ≤ 90 dagen oud is en de beoordeling "in orde" is;
    - handmatige uploads staan op *te beoordelen*;
    - toestellen per e-mailadres;
    - verouderde collectorversies.
  - **Bewaartermijn:** een geplande taak (Airflow of Snowflake Task) verwijdert rijen ouder dan 365 dagen.
- **Tableau:** een dashboard voor de CISO en security, met alleen-lezen toegang voor auditors. Toegang wordt geregeld in Tableau en Snowflake.
- **Beoordeling van handmatig bewijs:** security opent het bestand vanuit Tableau via de S3-sleutel. Hoe dat precies gebeurt, is open vraag H.

## 11. Codestructuur

```
cmd/prei-collector/        collector: CLI en statuspagina
cmd/prei-lambda/           Lambda-handler (mijlpaal 2)
internal/collector/
  detect/                  detectie per OS
  report/                  rapportformaat (§6), gedeeld met de Lambda
  ui/                      lokale statuspagina
  config/                  e-mailadres en toestel-ID (mijlpaal 2)
  transport/               versturen, wachtrij bij offline (mijlpaal 2)
  schedule/                install/uninstall per OS (mijlpaal 3)
internal/assess/           beoordeling, gedeeld door collector en Lambda
internal/intake/           validatie en S3-schrijflogica van de Lambda (mijlpaal 2)
web/                       statische pagina (mijlpaal 4)
deploy/                    infrastructuur als code (bv. Terraform of AWS CDK), nog te kiezen
```

## 12. Mijlpalen

1. ✅ **Detectie lokaal:** `prei-collector status` en de lokale statuspagina, voor de drie OS'en.
2. **Versturen:**
   - in de collector: `setup` (e-mailadres en toestel-ID) en `run`, plus een knop "Versturen" op de statuspagina;
   - op AWS: API Gateway, Lambda met validatie (`POST /v1/reports`) en de S3-bucket.
3. **Planning:** `install` en `uninstall`.
4. **Statische pagina:** downloads plus handmatige upload (`POST /v1/uploads`).
5. **Rapportering:** Airflow-DAG, de Snowflake-tabellen en -views, en het Tableau-dashboard.
6. **Distributie:** ondertekening (vraag B).

## 13. Open vragen

| # | Vraag | Voorstel |
|---|---|---|
| A | Welke AV-producten van derden worden in de organisatie effectief gebruikt (vooral op macOS en Linux)? | Inventariseren tijdens de testfase |
| B | Is er budget voor een Windows code signing-certificaat en een Apple Developer-account? | Uitgesteld |
| C | Hoeveel detail van scanresultaten: alleen het aantal gevonden bedreigingen, of ook de namen van de bedreigingen (nooit bestandspaden)? | Alleen het aantal (zo geïmplementeerd) |
| D | Rapportfrequentie: dagelijks, of ook bij elke aanmelding? | Dagelijks, en bij aanmelden |
| E | Aanvaardt de auditor het model "zelfverklaring zonder authenticatie" (§7, §8)? | **Afstemmen voor mijlpaal 2** |
| F | Welke drempels gelden voor "aandacht nodig" (§3.1)? | De voorlopige drempels van §3.1 bevestigen |
| G | Bestaan Airflow, Snowflake en Tableau al in de organisatie? Wie beheert ze, en in welk AWS-account komt PREI? | Inventariseren voor mijlpaal 2 |
| H | Hoe opent security een opgeladen bestand vanuit Tableau? | Een link via een kleine, beveiligde functie die een tijdelijke S3-link maakt, of rechtstreeks toegang tot de bucket voor security |
| I | Welke e-maildomeinen zijn toegelaten? | Lijst opvragen bij IT |
| J | Welke tool voor infrastructuur als code: Terraform of AWS CDK? | Wat het team al gebruikt |
| K | Welke domeinnaam krijgen de statische pagina en de API? | Bv. `prei.<bedrijf>.be` en `api.prei.<bedrijf>.be` |
