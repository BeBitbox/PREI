# PREI — Projectscope

> **P**rivé-toestellen **R**egistreren **E**n **I**nspecteren

Dit document beschrijft de scope van PREI. Het is het startpunt voor een nieuwe ontwikkelsessie, met een mens of met een AI-agent.
Het legt vast **wat** we bouwen en **waarom**, niet **hoe**. Technische keuzes staan bij [Open beslissingen](#7-open-beslissingen).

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

1. **Automatisch (voorkeur):** een klein script of een lichte agent leest de AV-status van het toestel uit en stuurt die naar PREI. Denk aan:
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
- **Bewaartermijnen** voor bewijsstukken en uploads moeten vastgelegd worden (zie open beslissingen).
- **Beveiliging:** uploads kunnen gevoelige info bevatten, zoals hostnames of bestandsnamen in scanrapporten. Ze moeten dus veilig opgeslagen worden en zijn alleen toegankelijk voor de eigenaar, IT-beheerders en auditors.
- **Taal:** de gebruikersinterface is in het Nederlands. Code en technische documentatie mogen in het Engels.

## 7. Open beslissingen

Deze punten moeten beslist worden **voordat** de implementatie begint:

| # | Vraag | Status |
|---|---|---|
| 1 | **Hosting:** eigen cloud (Azure / AWS / GCP) of on-premise? | Open |
| 2 | **Tech stack:** taal, framework, database, opslag voor uploads | Open |
| 3 | **Script of agent?** Een eenmalig script dat de gebruiker zelf draait, of een agent die periodiek automatisch rapporteert? | Open |
| 4 | **Geldigheid van bewijs:** hoe lang is een bewijs geldig (bv. 30 dagen)? | Open |
| 5 | **Herinneringen:** krijgen medewerkers automatisch een melding (mail/Teams) bij verouderd bewijs? | Open |
| 6 | **Aanvaarde AV-producten:** volstaat elke AV, of is er een lijst van goedgekeurde producten? | Open |
| 7 | **Bewaartermijn** van bewijsstukken en afgemelde toestellen | Open |
| 8 | **Rolbeheer:** hoe worden IT-beheerders en auditors aangeduid (bv. via Entra ID-groepen)? | Open |

## 8. Werkwijze voor een AI-agent

Ben je een AI-agent die met dit project start? Werk dan zo:

1. Lees dit document volledig.
2. **Begin niet meteen te coderen.** Stel eerst vragen over de open beslissingen in §7 en wacht op antwoord.
3. Doe daarna een voorstel voor architectuur en tech stack, met een korte motivatie, en laat het goedkeuren.
4. Werk in kleine, afgebakende stappen. Een logische eerste mijlpaal: inloggen via Entra ID plus handmatige toestelregistratie.
5. Werk dit document bij wanneer een beslissing genomen wordt: zet de status in §7 op *Beslist* en noteer de keuze.
