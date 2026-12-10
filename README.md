# PREI

> **P**rivé-toestellen **R**egistreren **E**n **I**nspecteren

PREI helpt de organisatie haar BYOD-policy (Bring Your Own Device) op te volgen.
Het systeem houdt bij **welke privé-toestellen** voor het werk gebruikt worden en **van wie** ze zijn.
Het levert ook **bewijs** dat er op die toestellen een actieve anti-virus draait.

PREI is een antwoord op een auditopmerking over het ontbreken van Mobile Device Management.
Het is bewust **geen volwaardige MDM**, maar een lichtgewicht registratie- en bewijssysteem.

## Status

🌱 Mijlpaal 1: de collector leest de anti-virus-status lokaal uit en toont die op een statuspagina in de browser. Er wordt nog niets verstuurd.

## Documentatie

- [Projectscope](docs/SCOPE.md): context, doel, wat in en buiten scope valt, en genomen beslissingen
- [Architectuur](docs/ARCHITECTURE.md): collector, Lambda, S3, Airflow, Snowflake en Tableau
- [Gegevensstroom](docs/FLOW.md): flowtekeningen van de hele keten

## Collector bouwen en testen

Vereist: [Go](https://go.dev/dl/) (versie volgens `go.mod`).

```bash
go run ./cmd/prei-collector                 # statuspagina in de browser (ook bij dubbelklik)
go run ./cmd/prei-collector status          # samenvatting + rapport in de terminal
go run ./cmd/prei-collector status --json   # enkel het rapport
```

Binaries bouwen voor alle platformen:

```bash
GOOS=windows GOARCH=amd64 go build -o dist/prei-collector.exe ./cmd/prei-collector
GOOS=darwin  GOARCH=arm64 go build -o dist/prei-collector-macos-arm64 ./cmd/prei-collector
GOOS=darwin  GOARCH=amd64 go build -o dist/prei-collector-macos-amd64 ./cmd/prei-collector
GOOS=linux   GOARCH=amd64 go build -o dist/prei-collector-linux-amd64 ./cmd/prei-collector
```

## Release maken

Een tag die begint met `v` maakt automatisch een GitHub Release, met de builds voor alle platformen en `SHA256SUMS`:

```bash
git tag v0.1.0
git push origin v0.1.0
```

- Een tag met een koppelteken, bv. `v0.2.0-rc.1`, wordt als *pre-release* gepubliceerd.
- De installatie-instructies bovenaan de release komen uit [`docs/release/notes.md`](docs/release/notes.md).
- Lokaal bouwen kan met `scripts/build-release.sh <versie> dist`.
- Alleen bouwen zonder te publiceren: start de workflow **release** handmatig via *Actions*. De bestanden verschijnen dan als artifact bij die run.
