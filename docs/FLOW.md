# PREI — Gegevensstroom

Dit document toont hoe gegevens door PREI stromen, van het toestel van de medewerker tot het dashboard van security.
De details staan in [ARCHITECTURE.md](ARCHITECTURE.md#10-server-kant-en-gegevensstroom).

## Overzicht

```mermaid
flowchart LR
    subgraph toestel["💻 Toestel van de medewerker"]
        collector["prei-collector<br/>(gepland, dagelijks)"]
        browser["Browser"]
    end

    subgraph aws["☁️ AWS"]
        page["Statische pagina<br/>S3 + CloudFront<br/>• collector downloaden<br/>• bewijs handmatig opladen"]
        apigw["API Gateway<br/>throttling + WAF"]
        lambda["Lambda (Go)<br/>validatie + beoordeling"]
        s3[("S3 intake-bucket<br/>reports/ · manual/ · evidence/")]
    end

    subgraph data["📊 Dataplatform"]
        airflow["Airflow<br/>DAG laadt nieuwe bestanden"]
        snowflake[("Snowflake")]
        tableau["Tableau-dashboard"]
    end

    security(["👤 CISO & security"])

    browser -- "1. pagina openen" --> page
    page -. "2. collector downloaden" .-> collector
    collector -- "3a. AV-rapport (JSON)" --> apigw
    browser -- "3b. handmatige upload<br/>(formulier + bestand)" --> apigw
    apigw --> lambda
    lambda -- "4. enkel als geldig:<br/>bestand schrijven" --> s3
    lambda -. "ongeldig: 400,<br/>niets opgeslagen" .-> apigw
    s3 -- "5. inlezen" --> airflow
    airflow -- "6. laden" --> snowflake
    snowflake -- "7. queries" --> tableau
    tableau -- "8. raadplegen" --> security
```

## Stap voor stap

| # | Stap | Wie / wat |
|---|---|---|
| 1 | De medewerker opent de **statische PREI-pagina**. Er is geen login. | Browser → S3 + CloudFront |
| 2 | De medewerker downloadt de **collector** voor zijn of haar OS. | Statische pagina |
| 3a | De collector stuurt dagelijks een **AV-rapport** (JSON), met het e-mailadres dat de medewerker bij de eerste start opgaf. | Collector → API Gateway → Lambda |
| 3b | Of: de medewerker vult op de pagina een **formulier** in (e-mail, toestel, AV-product) en laadt een **screenshot of scanrapport** op. | Browser → API Gateway → Lambda |
| 4 | De **Lambda valideert** het rapport of de upload. Is het geldig, dan voegt ze een beoordeling toe en schrijft ze **één bestand naar S3**. Is het ongeldig, dan stuurt ze een foutmelding terug en wordt er niets opgeslagen. | Lambda → S3 |
| 5–6 | **Airflow** leest de nieuwe bestanden in en laadt ze in **Snowflake**. | Airflow → Snowflake |
| 7–8 | **Tableau** toont per toestel de status. De **CISO en security** raadplegen het dashboard en beoordelen daar ook de handmatige uploads. | Snowflake → Tableau → CISO & security |

## Collector-rapport

```mermaid
sequenceDiagram
    autonumber
    participant C as prei-collector
    participant G as API Gateway
    participant L as Lambda
    participant S as S3

    Note over C: dagelijks via de planner van het OS
    C->>C: AV-status uitlezen
    C->>G: POST /v1/reports (JSON)
    G->>L: doorsturen (na throttling/WAF)
    L->>L: valideren (schema, e-maildomein, tijdstip, grootte)
    alt geldig
        L->>L: beoordeling toevoegen (internal/assess)
        L->>S: reports/dt=JJJJ-MM-DD/<id>.json
        L-->>C: 202 Accepted
    else ongeldig
        L-->>C: 400 + reden
        Note over C: rapport niet opnieuw versturen,<br/>fout tonen op de statuspagina
    end
    Note over C,G: niet bereikbaar? rapport lokaal bewaren<br/>en de volgende keer opnieuw proberen
```

## Handmatige upload

```mermaid
sequenceDiagram
    autonumber
    actor M as Medewerker
    participant P as Statische pagina
    participant G as API Gateway
    participant L as Lambda
    participant S as S3

    M->>P: formulier invullen + bestand kiezen
    P->>P: controle vooraf (type, grootte)
    P->>G: POST /v1/uploads (multipart)
    G->>L: doorsturen (na throttling/WAF)
    L->>L: valideren (velden, e-maildomein,<br/>bestandstype op inhoud, max. 4 MB)
    alt geldig
        L->>S: evidence/dt=JJJJ-MM-DD/<id>.<png|jpg|pdf>
        L->>S: manual/dt=JJJJ-MM-DD/<id>.json (metadata)
        L-->>P: 202 Accepted
        P-->>M: "Bedankt, je bewijs is ontvangen"
    else ongeldig
        L-->>P: 400 + reden
        P-->>M: foutmelding in gewone taal
    end
```

## Rapportering

```mermaid
flowchart LR
    s3[("S3<br/>reports/ · manual/ · evidence/")] --> dag["Airflow-DAG<br/>(bv. elk uur)"]
    dag -- "COPY INTO" --> raw[("Snowflake RAW<br/>één rij per bestand")]
    raw --> views["Snowflake-views<br/>• laatste status per toestel<br/>• geldig ≤ 90 dagen<br/>• handmatig, niet geverifieerd"]
    views --> tableau["Tableau"]
    tableau --> ciso(["CISO & security<br/>(toegang via Tableau)"])
    s3 -. "1 jaar bewaren<br/>(S3-lifecycle)" .-> del1(["verwijderd"])
    raw -. "1 jaar bewaren<br/>(geplande delete)" .-> del2(["verwijderd"])
```
