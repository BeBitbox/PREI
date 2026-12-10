# CLAUDE.md

Instructies voor AI-agents die aan PREI werken.

## Eerst lezen

Lees [`docs/SCOPE.md`](docs/SCOPE.md) volledig voordat je iets doet. Dat document is de bron van waarheid voor wat PREI wel en niet doet.
Lees daarna [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) en [`docs/FLOW.md`](docs/FLOW.md) voor het technische ontwerp. Wat daar als *voorstel* staat, is nog niet goedgekeurd.

## Werkwijze

- **Begin niet te coderen zolang er open beslissingen zijn** (§7 van SCOPE.md, alles wat daar niet als *Beslist* staat) die je werk raken. Stel eerst vragen.
- Stel architectuur- en stackkeuzes voor met een korte motivatie, en wacht op goedkeuring.
- Werk in kleine, afgebakende stappen. Eén mijlpaal per keer.
- Wordt er een beslissing genomen? Werk dan SCOPE.md bij: status *Beslist* en de gekozen optie.
- Blijf binnen de scope. Functies die in §5 *Buiten scope* staan, bouw je niet zonder expliciete vraag.

## Taal

- De gebruikersinterface en de gebruikersdocumentatie zijn in het **Nederlands**.
- Code, identifiers, commitberichten en technische commentaar zijn in het **Engels**.

## Privacy

PREI gaat over **privé-toestellen** van medewerkers, dus dataminimalisatie (GDPR) is een harde eis.
Verzamel nooit meer dan nodig is om de compliance-vraag te beantwoorden. Het gaat om de anti-virus-status, niet om bestanden, locatie, browsergeschiedenis en dergelijke.
