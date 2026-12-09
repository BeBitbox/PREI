# PREI — Projectscope

> **P**rivé-toestellen **R**egistreren **E**n **I**nspecteren

Dit document beschrijft de scope van PREI. Het is het startpunt voor een nieuwe ontwikkelsessie, met een mens of met een AI-agent.
Het legt vast **wat** we bouwen en **waarom**, niet **hoe**. Technische keuzes staan bij [Beslissingen](#7-beslissingen).

---

## 1. Context

- De organisatie heeft een **BYOD-policy** (Bring Your Own Device), maar die wordt niet afgedwongen of opgevolgd.
- Een **audit** heeft vastgesteld dat er geen Mobile Device Management (MDM) is.
- Een volwaardige MDM-oplossing is niet de bedoeling. We hebben een **lichtgewicht registratie- en bewijssysteem** nodig dat aantoont dat de BYOD-policy opgevolgd wordt.

## 2. Doel

PREI moet op elk moment twee vragen kunnen beantwoorden, ook voor een auditor:

1. **Welke privé-toestellen worden gebruikt voor het werk, en van wie zijn ze?**
2. **Draait er op elk van die toestellen een actieve, up-to-date anti-virus, en waar is het bewijs?**

## 3. Gebruikers en rollen

| Rol | Wat kan die rol? |
|---|---|
| **Medewerker** | Eigen toestellen registreren, wijzigen en afmelden. AV-bewijs aanleveren. Eigen compliance-status bekijken. |
| **IT-beheerder** | Alle toestellen en hun status bekijken. Bewijs goedkeuren of afkeuren. Herinneringen opvolgen. |
| **Auditor** (alleen lezen) | Overzichten en rapporten bekijken en exporteren. Niets wijzigen. |

Iedereen logt in met **Microsoft Entra ID (SSO)**. PREI beheert zelf geen wachtwoorden.

## 4. In scope

### 4.1 Toestelregistratie

- Ondersteunde platformen: **Windows, macOS, Linux** (laptops en desktops).
- Per toestel registreren we minstens:
  - eigenaar (gekoppeld aan de Entra ID-gebruiker)
  - type en merk/model
  - besturingssysteem en versie
  - een herkenbare naam of identificatie (bv. hostname of serienummer)
  - registratiedatum en status (actief / afgemeld)
- Een medewerker kan meerdere toestellen hebben.

### 4.2 Anti-virus-bewijs (combinatie)

1. **Automatisch (voorkeur):** een gepland script (zie §7) leest de AV-status van het toestel uit en stuurt die naar PREI. Denk aan:
   - Windows: Microsoft Defender-status (bv. via PowerShell `Get-MpComputerStatus`) of Windows Security Center voor AV van derden
   - macOS en Linux: de status van de geïnstalleerde AV-oplossing, voor zover die op te vragen is
   - te rapporteren gegevens: AV-product, is het actief, datum van de laatste definitie-update, datum en resultaat van de laatste scan
2. **Handmatig (fallback):** de medewerker laadt een screenshot of een geëxporteerd scanrapport op, bv. wanneer het script niet kan draaien of de AV-oplossing niet ondersteund wordt.

Voor elk bewijs bewaren we het tijdstip, de bron (automatisch of handmatig) en het toestel. Handmatig bewijs moet door een IT-beheerder **goedgekeurd** worden.

### 4.3 Compliance-overzicht

- Per toestel een status, bv. *compliant / bewijs verouderd / niet compliant / in afwachting van goedkeuring*.
- Een dashboard voor IT-beheerders en auditors.
- **Export** voor de audit (bv. CSV of PDF).
- Een **audit trail:** wie heeft wat wanneer geregistreerd, gewijzigd of goedgekeurd.

## 5. Buiten scope

Expliciet **niet** in deze fase:

- smartphones en tablets (iOS/Android)
- functies van een echte MDM: toestellen op afstand wissen of vergrendelen, apps of configuratie uitrollen, policies afdwingen op het toestel
- zelf een anti-virus leveren of installeren
- netwerktoegang blokkeren voor toestellen die niet compliant zijn (NAC)
- monitoring van wat medewerkers met hun toestel doen

## 6. Randvoorwaarden

- **Privacy (GDPR):** het gaat om **privé**-toestellen van medewerkers. We verzamelen alleen wat nodig is voor de compliance-vraag (dataminimalisatie). Het script of de agent leest **alleen AV-status** uit: geen bestanden, browsergeschiedenis, locatie en dergelijke. Medewerkers moeten transparant geïnformeerd worden over wat er verzameld wordt.
- **Bewaartermijn:** bewijsstukken en gegevens van afgemelde toestellen worden na 1 jaar automatisch verwijderd (zie §7).
- **Beveiliging:** uploads kunnen gevoelige info bevatten, zoals hostnames of bestandsnamen in scanrapporten. Ze moeten dus veilig opgeslagen worden en zijn alleen toegankelijk voor de eigenaar, IT-beheerders en auditors.
- **Taal:** de gebruikersinterface is in het Nederlands. Code en technische documentatie mogen in het Engels.

## 7. Beslissingen

| # | Vraag | Status | Keuze |
|---|---|---|---|
| 1 | **Hosting** | Beslist | **AWS** |
| 2 | **Tech stack** | Beslist (deels) | **Go (Golang)** voor de backend. Frontend, database en opslag voor uploads: de agent doet een voorstel binnen AWS. |
| 3 | **Script of agent?** | Beslist | **Gepland script:** de medewerker installeert het één keer als scheduled task (Windows), launchd-job (macOS) of cron-job/systemd-timer (Linux), waarna het periodiek de AV-status rapporteert. Liefst in Go, als één binary per OS. |
| 4 | **Geldigheid van bewijs** | Beslist | **90 dagen.** Daarna is het toestel *niet compliant*. |
| 5 | **Herinneringen** | Beslist | **Geen automatische meldingen.** IT-beheerders volgen op via het dashboard. |
| 6 | **Aanvaarde AV-producten** | Beslist | **Elke actieve, up-to-date AV** telt, ook ingebouwde zoals Microsoft Defender en macOS XProtect. |
| 7 | **Bewaartermijn** | Beslist | **1 jaar** voor bewijsstukken en gegevens van afgemelde toestellen. Daarna worden ze automatisch verwijderd. |
| 8 | **Rolbeheer** | Beslist | **In PREI zelf:** een IT-beheerder wijst rollen toe binnen de applicatie. Nog uit te werken: hoe de eerste beheerder aangeduid wordt (bv. via configuratie bij de installatie). |

## 8. Werkwijze voor een AI-agent

Ben je een AI-agent die met dit project start? Werk dan zo:

1. Lees dit document volledig.
2. **Begin niet meteen te coderen.** Controleer de beslissingen in §7 en stel vragen over wat nog open is.
3. Doe daarna een voorstel voor de architectuur en de rest van de stack (frontend, database, AWS-diensten), met een korte motivatie, en laat het goedkeuren.
4. Werk in kleine, afgebakende stappen. Een logische eerste mijlpaal: inloggen via Entra ID plus handmatige toestelregistratie.
5. Werk dit document bij wanneer een beslissing genomen wordt: zet de status in §7 op *Beslist* en noteer de keuze.
