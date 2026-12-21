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

### M1 – Technik-Test Bordkonsole ✅ (von Nick lokal getestet)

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
- **Beobachtung aus einem Probelauf:** Mit der Startabstimmung kommen pro Nacht 7 Schauer mit rund 35 Einschlägen. Ohne Automatisierung sind Schild und Panel nach zwei Schauern weg. Das trägt die Geschichte des Prototyps, ist aber eher zu hart. In M5 abgestimmt (siehe dort).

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
- **Entschieden: Schnittansicht.** Man ist eine Person, die auf der Station lebt. Die Station bleibt von außen sichtbar. Der Raum, in dem die Figur steht, wird aufgeschnitten gezeigt, mit Einrichtung je nach Modulart (Kojen und Kombüse, Labortische, Luke und Kisten, Regale, Serverschränke). Die Figur läuft mit WASD durch Module und Gänge.
- **Vorerst im Client:** Wo die Figur steht, weiß nur das Spiel. Sobald Orte für Aufgaben zählen (an einer Konsole stehen, etwas reparieren), muss die Position zur Welt-API.
- **`exit`** in der Shell steckt das Gerät weg.

### M5 – Prototyp „Der erste Schild“ ✅ (Spieltest offen)

Die sechs Schritte aus dem Konzept: Klickbau-Provisorium, Treffer, von Hand flicken, Schild als Code, Abgleich-Loop der Stations-KI, Schlafphase mit Logbuch am Morgen.

**Erfolgskriterium:** Die Schlafphase fühlt sich nach Belohnung an, und man will danach freiwillig ein zweites Objekt als Code anlegen. Danach: Spieltest durch Nick, Entscheidung, ob die Kernschleife trägt.

- **Stand (18.12.2026): gebaut, Spieltest durch Nick offen.** Kapitel 1 „Der erste Schild“ ist in 13 Aufgaben spielbar: Ankunft, Übergabenotiz lesen, Notschild mit dem Bauwerkzeug, erster Schauer mit Flicken, Schild als Code, zweiter Schauer, neu anwenden, `git commit`, MIRAs Abgleich einschalten, Schlafen, Nacht, Morgenbericht im Logbuch, Panel per `tofu import` übernehmen. Danach freies Spiel mit zufälligen Schauern.
- **Welt-API:** Story-Engine mit Aufgaben, MIRAs Texten und gestuften Hinweisen (Frage, Werkzeug, Erklärung, nie die Lösung) plus Hinweisen zur Lage (z. B. „`tofu init` fehlt“, Energiefehler). Tagsüber nur geskriptete Schauer, nachts die mit Seed. MIRAs Abgleich ist erst nach dem ersten Commit freigeschaltet; nachts wartet die Uhr, bis er nachgebaut hat. Neues Spiel über `POST /v1/game/new`.
- **Shell:** Übergabenotiz und `main.tf` von MIRA im Arbeitsordner, `mira` (help, status, hint, reconcile, log), der Abgleich als lesbares Skript `mira-reconciler`, das nur Committetes anwendet. Die Shell meldet jeden Befehl mit Exit-Code an die Welt-API, daraus kommen die Hinweise.
- **Spiel:** Hauptmenü und Pause (Esc, hält die Stationszeit an), Aufgabenbox, MIRA im Dialogkasten, Hinweis mit H, Flicken (E halten), Bauwerkzeug (B), Koje (E), Schlafphase, Logbuch (L), Abschlusskarte mit Rückblick.
- **Geprüft in der Cloud:** Go-Tests, `provider/test-e2e.sh`, `shell/test.sh` (21/21), `shell/test_story.py` (das Kapitel über die echte Konsole) und das ganze Kapitel in Godot mit `tools/dev/play.sh game/dev/scenarios/chapter1.txt`, Screenshots angesehen. **Nicht** geprüft: macOS (Tasten, Retina, Trackpad) und wie es sich für einen Menschen anfühlt.
- **Abstimmung:** Erster Schauer 5 Treffer (der letzte zerstört jeden Notschild), zweiter 3. Nachts im Probelauf 23 Einschläge, Schild dreimal gefallen, dreimal von MIRA neu gebaut, Panel überlebt.
- **Kapitel 2 „Das Labor“ (18.12.2026):** sieben Aufgaben: Habitat per `tofu import` übernehmen, Labor per Referenz andocken, vier Panels mit `count`, Schild am Labor (Energiebudget), commit, `tofu state list`, schwerer Schauer. Die Story-Engine kennt jetzt mehrere Kapitel (`next`, Signal `next_chapter`). Dazu Pixel-Schrift (`tools/pixelart/make_font.py`), Logo, Ton (`tools/sound/make_sfx.py`, Autoload `Sfx`), ganzzahlige Skalierung und Erfolge aus dem Konzept (elf, von „Erster grüner Plan“ bis zum Anti-Erfolg „ClickOps-Baron“; Welt-API `story/achievements.go`, Liste im Menü). Die Shell meldet Pipes jetzt wie `pipefail`: `tofu plan | tail` zählt nicht als Erfolg, wenn `tofu` scheitert. Geprüft wie Kapitel 1: Go-Tests, `shell/test_story.py` mit Kapitel 2, Godot mit `chapter2.txt`. **Nicht** geprüft: wie der Ton klingt.
- **Feldhandbuch und Kapitel 3 „Die Fähre“ (21.12.2026):** MIRAs Codeleser liest nach jedem `tofu`-Befehl die OpenTofu-Dateien (echtes HCL, `hashicorp/hcl/v2`) und schaltet Seiten im Feldhandbuch frei (Logbuch, Reiter mit Tab; `mira handbuch` in der Shell), 98 Seiten in neun Gruppen mit je einem Erfolg. Kapitel 2 hat zwei neue Aufgaben (`output`, `depends_on`). Kapitel 3: Passagierliste der Fähre über einen zweiten Provider mit `alias` und `data "station_manifest"`, Dock und Schleuse mit `prevent_destroy`, Kojen aus der Liste (`for_each`; mit `count` rücken sie auf, wenn Oskar zurückfliegt, Ausweg `moved`), Mk2-Schild im Staubstrom mit `create_before_destroy`, `locals` und `provider::station::power_for`. Geprüft: Go-Tests, `provider/test-e2e.sh` (mit Fähre), `shell/test.sh`, `shell/test_story.py` (81/81, Kapitel 1 bis 3 mit echtem `tofu`), Godot mit `chapter1.txt` bis `chapter3.txt`. Schleuse, Kojen und Fähre sind in Godot noch nicht zu sehen. Plan dazu in [`tofu-alles.md`](tofu-alles.md).
- **Bekannt:** Im freien Spiel kann ein beschädigtes Panel so wenig Strom liefern, dass MIRA den Schild nicht mehr bauen kann. Von Hand flicken (E im Habitat) hilft. Ob das eine gute Lektion oder Frust ist, zeigt der Spieltest.

### M6 – Laufbahn und Bevölkerung (Prototyp 2)

Siehe den Abschnitt unten. Erst nach M5, weil es auf der Kernschleife aufbaut.

### Danach

Ebene 2 (Kubernetes), Hinweissystem, Achievements, Szenario-Format, weitere Decks. Reihenfolge wird nach M5/M6 neu geplant.

Vorschlag vom 21.12.2026: [`tofu-alles.md`](tofu-alles.md) plant, wie das Spiel jede Blockart und jedes wichtige Werkzeug von OpenTofu 1.13 einmal sinnvoll benutzen lässt (sechs neue Kapitel als Geschichten, in denen die Funktionen gemischt vorkommen, dazu Feldhandbuch, Funkaufträge und neue Erfolge).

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

## Neue Ideen: Werkzeuge wachsen mit (Freischaltungen)

Nicks Idee, noch nicht festgelegt: Am Anfang macht man viel von Hand, mit einfachen Werkzeugen. Wer besser wird, schaltet über Erfolge (Achievements) bessere Werkzeuge frei, bis hin zu einer IDE mit Autovervollständigung.

### Grundsatz

Freischaltungen sind echte Werkzeuge und echte Konfiguration, kein Spielzeug-Ersatz („Das Spiel lügt nie über die Werkzeuge“). Freigeschaltet heißt: Das Spiel richtet es im Shell-Container ein, zum Beispiel per Konfigurationsdatei, Paket oder Plugin.

Weil es eine echte Shell ist, kann man vieles auch selbst einschalten (`:syntax on` in vim). Das ist kein Schummeln, sondern Neugier, und könnte selbst ein Erfolg sein („Selbst ist die Crew“).

### Mögliche Stufen

| Stufe | Werkzeuge | Freigeschaltet durch (Beispiele) |
| --- | --- | --- |
| Start | bash ohne Extras, `nano` und `vim` ohne Konfiguration, kein Highlighting | – |
| 1 | Syntaxhervorhebung für HCL in vim und nano, farbiger Prompt mit Git-Zweig | erstes `tofu apply` ohne Fehler |
| 2 | Tab-Vervollständigung für `tofu`, `kubectl`, `git`; Shell-Verlauf mit Suche | zehn Änderungen sauber per Code |
| 3 | Terminal mit Tabs und geteilten Flächen (siehe unten) | erste Nacht ohne Verlust |
| 4 | Editor im Gerät: Godot-`CodeEdit` mit Hervorhebung für HCL und YAML | erstes eigenes Modul (`module`-Block) |
| 5 | IDE-Funktionen: Autovervollständigung und Fehler beim Tippen über einen echten Language Server (`tofu-ls`), Schema aus `tofu providers schema -json` | Laufbahnstufe, etwa „Systemtechnikerin“ |

### Technik (Skizze)

- Die Welt-API führt Erfolge und Freischaltungen (SQLite) und leitet sie aus echten Ereignissen ab: Provider-Aufrufe, Logbuch, später `tofu show -json`.
- Die Shell fragt beim Start und auf Wunsch `$DRIFT_API/v1/unlocks` ab. Kleine Skripte schalten danach Konfiguration ein (`~/.vimrc`, `~/.nanorc`, Completion-Dateien). Installiert ist alles schon im Image, nur nicht eingerichtet.
- Erfolge erscheinen im Logbuch und als kurze Meldung im Gerät.

### Offen

- Woran misst man „besser werden“? Vorschlag: an sauberen Ergebnissen (kein Drift am Morgen, `plan` vor `apply`, kleine Commits), nicht an Tempo.
- Wie viel Hand-Arbeit am Anfang macht Spaß und ab wann nervt es?

## Neue Ideen: Das Terminal ausbauen

Nick nutzt Ghostty und wünscht sich Tabs und geteilte Flächen wie dort. Zwei Wege, die sich ergänzen:

1. **tmux im Container:** echt, lernbar, läuft überall. Kann eine Freischaltung und eine eigene kleine Lektion sein.
2. **Geteilte Flächen im Gerät selbst**, wie bei Ghostty: mehrere GodotXterm-Terminals nebeneinander, jedes mit eigener Sitzung. Das Protokoll trägt das schon: Jede Sitzung hat ein eigenes Token im Handshake (`DRIFT <token> <cols> <rows>`).

Dazu eine Konfigurationsdatei fürs Gerät (Tasten, Farben, Schrift), die im Repo des Spielers liegt und als Code geändert wird. Damit wird sogar das Werkzeug selbst „deklariert“.

## Das Gerät und die Spielwelt

Problem: Wenn die Konsole den Bildschirm füllt, sieht man die Station nicht mehr.

- **Umgesetzt:** zwei Lagen. *Seite* (Standard): Das Gerät steht rechts, die Station bleibt links sichtbar, und die Kamera rückt sie in den freien Teil. *Vollbild* (F2): Das Gerät nimmt fast alles ein. In beiden Lagen zeigt eine Statusleiste im unteren Rahmen Zeit, Energie und Warnungen, und eine Leuchte oben rechts blinkt bei Gefahr.
- **Später denkbar:** ein kleines Außenkamera-Bild im Gerät (zweiter Viewport auf dieselbe Welt), das Gerät meldet sich bei einem Ernstfall von selbst, und die Figur trägt das Gerät sichtbar in der Hand.

## Arbeitsteilung Cloud und lokal

| Was | Cloud-Session | Lokal bei Nick |
| --- | --- | --- |
| Go-Code, Provider, Welt-API, Tests | bauen und testen | optional |
| Shell-Container | bauen und per TCP testen | starten |
| Kubernetes (`kind`) | siehe Hinweis in `AGENTS.md` | starten |
| Pixel-Art | rendern und ansehen | nachbessern (Pixelorama) |
| Godot-Szene und Bordkonsole | Dateien schreiben, ohne Godot | spielen und beurteilen |
