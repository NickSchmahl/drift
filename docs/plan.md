# Drift – Plan

Stand: 17.12.2026. Lebendes Dokument: wird bei jedem Meilenstein angepasst.

## Leitidee für die Reihenfolge

Zuerst die riskanteste Frage klären, dann in die Breite gehen. Die riskanteste Frage ist die aus dem Konzept: Fühlt sich der Moment „ich muss nicht mehr selbst flicken“ gut genug an, um ein ganzes Spiel zu tragen? Alles bis zum Prototyp dient nur dieser Frage. Erst danach kommen Laufbahn, Bevölkerung und Ebene 2.

Jeder Meilenstein endet mit etwas, das Nick lokal ausprobieren kann (siehe [`lokal-spielen.md`](lokal-spielen.md)).

## Meilensteine

### M0 – Fundament ✅

- Repo, Konzept, Stiltest, Agentenregeln.
- Cloud-Umgebung mit `tofu`, `kubectl`, `kind`, `socat`, `go`, `docker`.
- Anleitung für das lokale Ausprobieren.

### M1 – Technik-Test Bordkonsole (gebaut, lokaler Test durch Nick offen)

Ziel: Das Terminal im Spiel spricht mit einer echten Shell im Container.

- `shell/Dockerfile`: Image mit `bash`, `git`, `tofu`, `kubectl`, `vim`, `socat`. `socat` auf Port 7681, dazu Handshake und Port 7682 für die Fenstergröße.
- `game/`: minimales Godot-Projekt mit GodotXterm, Szene `console/console.tscn`, Verbindung per `StreamPeerTCP` zum Container.
- `compose.yaml` im Repo-Root: startet die Shell (später auch Welt-API).
- **In der Cloud geprüft:** Image baut; `shell/test.sh` besteht 13/13 Prüfungen (Handshake unsichtbar, Größe aus Handshake, Größenänderung, 256 Farben, farbiges `ls`, `tofu`, `kubectl`, `git`, `vim` mit alternativem Bildschirm und Speichern). GDScript besteht `gdparse` und `gdlint`.
- **Nur lokal prüfbar:** Darstellung im Godot-Fenster. Kriterium aus dem Konzept: Farben, Cursor und `vim` sauber.

### M2 – Welt-API, Gerüst ✅

- Go-Modul `world-api/`: HTTP-Server, SQLite (`modernc.org/sqlite`, ohne CGO), WebSocket für den Client.
- Stationszustand: Module, Energie, Objekte mit Herkunft `declared` oder `provisional` (Provisorium).
- Simulations-Tick mit Seed und Zeitraffer-Faktor; Ereignis-Fahrplan aus dem Seed, mit Vorwarnzeit.
- Logbuch als Tabelle; jeder Treffer, Ausfall und Wiederaufbau wird ein Eintrag.
- Tests in Go für Tick, Seed-Determinismus und Energieprüfung.
- **Stand:** gebaut und getestet (`go test -race ./...`: Welt, Speicherung mit Neustart, HTTP, WebSocket). Läuft per Compose zusammen mit der Shell; die Shell erreicht die API unter `$DRIFT_API`. Beschreibung in [`world-api/README.md`](../world-api/README.md).
- **Beobachtung aus einem Probelauf:** Mit der Startabstimmung kommen pro Nacht 7 Schauer mit rund 35 Einschlägen. Ohne Automatisierung sind Schild und Panel nach zwei Schauern weg. Das trägt die Geschichte des Prototyps, ist aber eher zu hart. Abstimmen in M5.

### M3 – Provider `drift/station` ✅

- Terraform Plugin Framework, Ressourcen `station_module`, `station_solar_array`, `station_shield`.
- Echte Diagnosen: Energiebudget überschritten, Andockpunkt belegt.
- `import` für Module der Vorgängercrew vorbereiten (wird im Prototyp schon für das Habitat gebraucht, falls es „undokumentiert“ startet).
- Lokale Installation über `dev_overrides` in einer `.tofurc` in der Shell, keine Registry nötig.
- Akzeptanztests gegen eine laufende Welt-API.
- **Stand:** gebaut. Statt `dev_overrides` liegt der Provider als lokaler Mirror im Shell-Container, damit `tofu init` und das Lockfile wie bei einer echten Registry funktionieren (wichtig für die Lektion „Provider-Versionen“). `provider/test-e2e.sh` spielt mit echtem `tofu` durch: Import, Bau, Energiefehler mit Diagnose an der richtigen Zeile, Nacht, Drift, Wiederaufbau, Abbau. Import (CLI und `import`-Block) übernimmt Bestand als „deklariert“.
- **Erkenntnis:** Werden Panel und Schild nach einer Nacht gemeinsam neu gebaut, kann der Schild am Energiebudget scheitern, wenn er vor dem Panel dran ist. Das ist eine gute Lektion zu Abhängigkeiten (`depends_on`).

### M4 – Station im Bild ✅ (lokaler Test offen)

- Pixel-Art-Pipeline ausbauen: `tools/pixelart/palette.py` (gemeinsame Palette), Bibliothek für `iso`, `box`, Ebenen und Umriss, Ausgabe einzelner Sprites und Sprite-Sheets nach `game/assets/`.
- Glanzkante an Boxen durchgehend machen (bekannte Schwäche).
- Godot-Szene: isometrische Ansicht, die ihren Zustand ausschließlich über den WebSocket der Welt-API bekommt.
- Provisorien flackern, Treffer sprühen Funken.
- **Prüfbar in der Cloud:** Sprites rendern und ansehen. Godot-Szene nur lokal.
- **Stand:** `tools/pixelart/` ist jetzt eine Bibliothek (`palette.py`, `pxl.py`), die Glanzkante ist durchgehend. `make_sprites.py` erzeugt fünf Modularten, Gänge, Panel, Schild, Meteorit, Explosion und Partikel. In Godot liegt die Station links und die Konsole rechts. Die Ansicht folgt nur dem WebSocket. Die Welt-API meldet dafür zusätzlich `shower_active`. Geprüft in der Cloud: Sprites und eine zusammengesetzte Vorschau angesehen, GDScript mit `gdparse`/`gdlint`, WebSocket-Nachrichten gegen die echte Welt-API. **Nicht** geprüft: die Szene in Godot selbst.
- **Nach Nicks erstem Test:** Die Station füllt das Fenster, die Konsole ist ein Handgerät zum Herausholen (F1 / ⌘T) statt einer festen Hälfte. Die Konsolenschrift war unscharf, weil GodotXterm über eine eigene Textur zeichnet, die bei Retina vergrößert wurde. Jetzt zeichnet sie 1:1.
- **Offen (Nicks Idee):** Man ist eine Person, die auf der Station lebt und sich bewegt. Noch zu entscheiden: wo und wie die Figur läuft.

### M5 – Prototyp „Der erste Schild“

Die sechs Schritte aus dem Konzept: Klickbau-Provisorium, Treffer, von Hand flicken, Schild als Code, Abgleich-Loop der Stations-KI, Schlafphase mit Logbuch am Morgen.

**Erfolgskriterium:** Die Schlafphase fühlt sich nach Belohnung an, und man will danach freiwillig ein zweites Objekt als Code anlegen. Danach: Spieltest durch Nick, Entscheidung, ob die Kernschleife trägt.

### M6 – Laufbahn und Bevölkerung (Prototyp 2)

Siehe den Abschnitt unten. Erst nach M5, weil es auf der Kernschleife aufbaut.

### Danach

Ebene 2 (Kubernetes), Hinweissystem, Achievements, Szenario-Format, weitere Decks. Reihenfolge wird nach M5/M6 neu geplant.

## Neue Ideen: Laufbahn statt Heldenstart

Ideen von Nick vom 17.12.2026, hier als Vorschlag ausformuliert. Noch nicht festgelegt.

### Kern

Man beginnt nicht als die eine Ingenieurin, die alles rettet, sondern als ganz normales neues Crewmitglied auf einer großen Station mit einigen hundert Bewohnern. Anfangs gibt es kaum Verantwortung: überwachen, einfache Routineaufgaben, Dinge des täglichen Bedarfs herstellen. Mit jedem Aufstieg kommen größere Systeme und größere Gefahren dazu. Meteoriten und Schilde sind dann kein Einstieg mehr, sondern eine Beförderung.

### Alltag auf der Station (erste Ränge)

Mögliche Routineaufgaben, die sich gut als Code und Betrieb abbilden lassen:

| Alltag | Was man tut | Was es lehrt |
| --- | --- | --- |
| Hydroponik, Kantine | Anbaubecken anlegen, Ernte und Mahlzeiten planen | Ressourcen deklarieren, `count`, Variablen |
| Wasseraufbereitung | Filter wechseln, Durchfluss überwachen | Logs lesen, Schwellwerte, später Probes |
| Sanitär und Abfall | Recycler warten, Verstopfungen finden | Fehlersuche, `describe`, Ereignisse lesen |
| Sauerstoff (Elektrolyse) | Anlagen überwachen, Störungen melden | Metriken, Alerts |
| Lager und Ausgabe | Bestände zählen, Lieferungen einbuchen | Zustand vs. Realität, Drift, `import` |
| Schichtplan | Wer arbeitet wann wo | Replikas, Verteilung, Kapazität |

### Bevölkerung als Last

Die Bewohner sind die Nutzer der Plattform. Ihr Bedarf erzeugt die Last: Essenszeiten sind Lastspitzen, Schichtwechsel verschieben den Bedarf, ein ankommendes Versorgungsschiff bringt neue Leute. Ihre Zufriedenheit ist das Maß für Verfügbarkeit, also eine Art Service-Level. Das macht Autoscaling, Prioritäten und Ausfälle greifbar, ohne neue Mechaniken zu erfinden.

### Stufen der Gesellschaft

Verschiedene Gruppen mit unterschiedlichen Bedürfnissen und Prioritäten, zum Beispiel Kommandantur, Ingenieurwesen, Forschung, Versorgung, Familien und Zivilisten. Das passt zu PriorityClasses und Eviction (wer bekommt bei Energiemangel zuerst nichts?) und zu RBAC (wer darf was?). Es ist auch Stoff für Geschichten und Konflikte.

### Laufbahn statt Decks?

Ein Vorschlag, wie Laufbahn und Decks aus dem Konzept zusammenpassen: Jeder Rang schaltet ein Deck frei.

| Rang | Aufgaben | Lernpfad (Konzept-Deck) |
| --- | --- | --- |
| Neue Crew | Überwachen, Routine, Logbuch führen | Shell und Git (0) |
| Technikerin / Techniker | Versorgungsanlagen als Code | OpenTofu Grundlagen (1) |
| Anlagenverantwortung | Übernahme der undokumentierten Altanlagen | OpenTofu fortgeschritten (2) |
| Schichtleitung | Bordsysteme betreiben, abstrakt | Kubernetes Einstieg (neu) |
| Systemingenieurin / -ingenieur | Bordsysteme bauen und ausrollen | Container (3), Kubernetes (4) |
| Leitstand | Außenhülle, Meteoriten, Schilde, Notfälle | Betrieb und Observability (5) |
| Sicherheit | Kommunikation und Abwehr | Sicherheit (6) |
| Werftleitung | Automatisierte Auslieferung | CI/CD und GitOps (7) |
| Chefingenieurin / -ingenieur | Die ganze Station | Alles zusammen (8) |

### Kubernetes erst abstrakt, dann echt

Damit der Grundsatz „das Spiel lügt nie“ hält, sollte „abstrakt“ nicht heißen, dass wir Kubernetes nachbauen. Vorschlag:

1. **Abstrakt, aber echt:** Zuerst arbeitet man mit eigenen, einfachen Ressourcen im echten Cluster, etwa `kind: Workstation` oder `kind: Shift` (CRDs). Ein kleiner Operator übersetzt sie in Deployments. Man benutzt echtes `kubectl get`, `apply`, `describe` und echte Logs, sieht aber nur wenige, sprechende Felder.
2. **Unter die Haube schauen:** Später zeigt `kubectl get deployments`, was der Operator angelegt hat. Man übernimmt die Deployments selbst.
3. **Echt:** Danach arbeitet man direkt mit Deployments, Services, Probes und so weiter.

Das ist zugleich eine schöne Spiegelung des Konzepts: Operatoren und CRDs (Deck 8) kennt man dann schon als Benutzer, lange bevor man selbst einen schreibt.

### Offene Fragen dazu

- Bleibt der erste Prototyp beim Schild (Kernschleife testen), oder wird er zu einem Alltags-Prototyp, etwa „Die erste Schicht“ in der Hydroponik? Empfehlung: Schild zuerst, weil er die riskanteste Frage am direktesten prüft. Die Laufbahn kommt mit M6.
- Wie sichtbar sind die Bewohner? Als Figuren in der Welt, nur als Zahlen und Stimmungen, oder beides?
- Wie viel Geschichte und Figuren braucht der Aufstieg (Vorgesetzte, Kolleginnen, Beförderungsgespräche)?
- Gibt es echtes Scheitern (Degradierung), oder nur Rückschläge?

## Arbeitsteilung Cloud und lokal

| Was | Cloud-Session | Lokal bei Nick |
| --- | --- | --- |
| Go-Code, Provider, Welt-API, Tests | bauen und testen | optional |
| Shell-Container | bauen und per TCP testen | starten |
| Kubernetes (`kind`) | siehe Hinweis in `AGENTS.md` | starten |
| Pixel-Art | rendern und ansehen | nachbessern (Pixelorama) |
| Godot-Szene und Bordkonsole | Dateien schreiben, ohne Godot | spielen und beurteilen |
