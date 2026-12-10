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

| Rol | Wat kan die rol? | Via |
|---|---|---|
| **Medewerker** | De collector downloaden en installeren, of AV-bewijs handmatig opladen. De status van het eigen toestel bekijken. | Statische PREI-pagina en de lokale statuspagina van de collector. **Geen login.** |
| **CISO en security** | Alle toestellen en hun status bekijken. Handmatig opgeladen bewijs beoordelen. Opvolgen wie niet in orde is. | **Tableau**-dashboard |
| **Auditor** (alleen lezen) | Overzichten bekijken en exporteren. | **Tableau**-dashboard |

PREI heeft **geen eigen login en geen eigen rolbeheer**. De medewerker geeft zelf het e-mailadres op. Wie het dashboard mag zien, wordt geregeld in Tableau en Snowflake.

## 4. In scope

### 4.1 Toestelregistratie

- Ondersteunde platformen: **Windows, macOS, Linux** (laptops en desktops).
- Per toestel registreren we minstens:
  - eigenaar: het **e-mailadres dat de medewerker zelf opgeeft** (niet geverifieerd, zie §6)
  - type en merk/model
  - besturingssysteem en versie
  - een herkenbare naam of identificatie (bv. hostname of serienummer)
  - datum van het eerste en het laatste rapport
- Een medewerker kan meerdere toestellen hebben.

### 4.2 Anti-virus-bewijs (combinatie)

1. **Automatisch (voorkeur):** een gepland script (zie §7) leest de AV-status van het toestel uit en stuurt die naar de PREI-Lambda op AWS. Denk aan:
   - Windows: Microsoft Defender-status (bv. via PowerShell `Get-MpComputerStatus`) of Windows Security Center voor AV van derden
   - macOS en Linux: de status van de geïnstalleerde AV-oplossing, voor zover die op te vragen is
   - te rapporteren gegevens: AV-product, is het actief, datum van de laatste definitie-update, datum en resultaat van de laatste scan
2. **Handmatig (fallback):** de medewerker vult op de statische PREI-pagina een formulier in en laadt een screenshot of een geëxporteerd scanrapport op, bv. wanneer het script niet kan draaien of de AV-oplossing niet ondersteund wordt. Ook dit gaat naar de PREI-Lambda.

De Lambda **valideert** elk rapport en elke upload. Enkel wat geldig is, wordt als bestand op **S3** bewaard. Voor elk bewijs bewaren we het tijdstip, de bron (automatisch of handmatig) en het toestel.
Handmatig bewijs is **niet automatisch geverifieerd**: het verschijnt in Tableau als *handmatig, te beoordelen*, en security beoordeelt het daar.

### 4.3 Compliance-overzicht

De gegevens gaan van S3 via **Airflow** naar **Snowflake** en worden getoond in **Tableau** (zie [FLOW.md](FLOW.md)).

- Per toestel een status, bv. *compliant / bewijs verouderd / niet compliant / handmatig, te beoordelen*.
- Een **Tableau-dashboard** voor de CISO, security en auditors.
- **Export** voor de audit, via Tableau.
- Een **audit trail:** elk ontvangen rapport en elke upload blijft als apart, onveranderd bestand bewaard op S3 en als rij in Snowflake, tot de bewaartermijn verloopt.

## 5. Buiten scope

Expliciet **niet** in deze fase:

- smartphones en tablets (iOS/Android)
- een eigen web-applicatie met login, rollen of goedkeuringsflow: rapportering gebeurt in Tableau
- functies van een echte MDM: toestellen op afstand wissen of vergrendelen, apps of configuratie uitrollen, policies afdwingen op het toestel
- zelf een anti-virus leveren of installeren
- netwerktoegang blokkeren voor toestellen die niet compliant zijn (NAC)
- monitoring van wat medewerkers met hun toestel doen

## 6. Randvoorwaarden

- **Privacy (GDPR):** het gaat om **privé**-toestellen van medewerkers. We verzamelen alleen wat nodig is voor de compliance-vraag (dataminimalisatie). Het script of de agent leest **alleen AV-status** uit: geen bestanden, browsergeschiedenis, locatie en dergelijke. Medewerkers moeten transparant geïnformeerd worden over wat er verzameld wordt.
- **Bewaartermijn:** bewijsstukken en gegevens van afgemelde toestellen worden na 1 jaar automatisch verwijderd (zie §7).
- **Beveiliging:** uploads kunnen gevoelige info bevatten, zoals hostnames of bestandsnamen in scanrapporten. De S3-bucket is privé en versleuteld. Alleen de Lambda (schrijven), Airflow (lezen) en security hebben toegang.
- **Geen authenticatie:** de pagina en de Lambda zijn bereikbaar zonder login, en de collector meldt zich niet aan. Gevolgen:
  - het e-mailadres en de gegevens zijn **zelfverklaard** en niet geverifieerd;
  - iedereen die het adres van de Lambda kent, kan gegevens insturen. De Lambda moet daarom streng valideren en het verkeer beperken (zie ARCHITECTURE §10.3).
  
  Dit moet **expliciet met de auditor afgestemd** worden.
- **Taal:** de gebruikersinterface is in het Nederlands. Code en technische documentatie mogen in het Engels.

## 7. Beslissingen

| # | Vraag | Status | Keuze |
|---|---|---|---|
| 1 | **Hosting** | Beslist | **AWS** |
| 2 | **Tech stack** | Beslist | **Go** voor de collector en de Lambda. Statische pagina op **S3 + CloudFront**. Opslag op **S3**, verwerking met **Airflow**, data in **Snowflake**, rapportering in **Tableau**. |
| 3 | **Script of agent?** | Beslist | **Gepland script:** de medewerker installeert het één keer als scheduled task (Windows), launchd-job (macOS) of cron-job/systemd-timer (Linux), waarna het periodiek de AV-status rapporteert. Liefst in Go, als één binary per OS. |
| 4 | **Geldigheid van bewijs** | Beslist | **90 dagen.** Daarna is het toestel *niet compliant*. |
| 5 | **Herinneringen** | Beslist | **Geen automatische meldingen.** Security volgt op via het Tableau-dashboard. |
| 6 | **Aanvaarde AV-producten** | Beslist | **Elke actieve, up-to-date AV** telt, ook ingebouwde zoals Microsoft Defender en macOS XProtect. |
| 7 | **Bewaartermijn** | Beslist | **1 jaar** voor bewijsstukken en gegevens van afgemelde toestellen. Daarna worden ze automatisch verwijderd. |
| 8 | **Rolbeheer** | Beslist | **Geen rolbeheer in PREI.** Toegang tot de gegevens wordt geregeld in Tableau en Snowflake. *(Vervangt de eerdere keuze "in PREI zelf".)* |
| 9 | **Gegevensstroom** | Beslist | Collector en handmatige upload → **AWS Lambda** (validatie) → **S3** → **Airflow** → **Snowflake** → **Tableau**. Zie [FLOW.md](FLOW.md). |
| 10 | **Identificatie van de medewerker** | Beslist | **Geen login.** De medewerker vult het e-mailadres zelf in: bij de eerste start van de collector of in het uploadformulier. |
| 11 | **Authenticatie van de collector** | Beslist | **Geen.** Het rapport bevat het e-mailadres en een willekeurig toestel-ID. De Lambda beschermt zich met validatie en throttling. |
| 12 | **Goedkeuring van handmatig bewijs** | Beslist | **Beoordeling in Tableau** door security. Er is geen aparte goedkeuringsstap in PREI. |

## 8. Werkwijze voor een AI-agent

Ben je een AI-agent die met dit project start? Werk dan zo:

1. Lees dit document volledig.
2. **Begin niet meteen te coderen.** Controleer de beslissingen in §7 en stel vragen over wat nog open is.
3. Lees [ARCHITECTURE.md](ARCHITECTURE.md) en [FLOW.md](FLOW.md) voor het technische ontwerp.
4. Werk in kleine, afgebakende stappen, volgens de mijlpalen in ARCHITECTURE §12.
5. Werk dit document bij wanneer een beslissing genomen wordt: zet de status in §7 op *Beslist* en noteer de keuze.
