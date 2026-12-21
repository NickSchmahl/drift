# world-api

Die Welt-API ist der einzige Ort mit Spiellogik. Sie führt den Stationszustand in SQLite, lässt die Zeit laufen, löst Meteoritenschauer aus (mit Seed) und schreibt das Logbuch. Der Provider `drift/station` spricht HTTP mit ihr, das Godot-Spiel hört per WebSocket zu.

## Starten

```bash
go run ./cmd/world-api
```

Oder mit Docker über `compose.yaml` im Repo-Root: `docker compose up -d world-api`.

| Variable | Bedeutung | Standard |
| --- | --- | --- |
| `DRIFT_ADDR` | Adresse | `:8080` |
| `DRIFT_DB` | SQLite-Datei | `drift.db` |
| `DRIFT_SEED` | Seed einer neuen Station; eine bestehende Datenbank behält ihren | `1` |
| `DRIFT_SPEED` | Stationssekunden pro echter Sekunde, überschreibt den gespeicherten Wert | gespeicherter Wert, neu 30 |
| `DRIFT_DEV` | `1` schaltet Routen für Tests frei, die die Welt ohne Story steuern (`POST /v1/dev/ferry`) | aus |

Neu anfangen: Datenbank löschen (`rm drift.db*`, bzw. `docker compose down -v`).

## Welt

- **Objekte:** `module`, `solar_array`, `shield`, `airlock`, `berth`. Jedes hat `origin`: `declared` (aus Code), `provisional` (von Hand gebaut) oder `legacy` (Bestand der Vorgängercrew), dazu `health` (0–100) und den abgeleiteten `status` (`online`, `damaged`, `unpowered`, bei Mk2-Schilden zuerst `starting`).
- **Schilde Mk1 und Mk2:** `model` ist `mk1` (Standard) oder `mk2`. Mk2 gibt es erst, wenn die Fähre ihn gebracht hat. Er braucht `strength × 3 / 4` Energie, nimmt halben Schaden und läuft zwei Minuten Stationszeit an; solange hält er nichts.
- **Schleuse und Kojen:** Eine Schleuse (`airlock`) gehört an ein Dock, eine je Dock. Eine Koje (`berth`) gehört in ein Habitat, hat einen `occupant` von der Passagierliste der Fähre (eine Koje je Person) und braucht 2 Energie. Hat die Fähre angedockt, ist die Person eingezogen (`occupied`); eine belegte Koje lässt sich nicht abreißen.
- **Fähre:** Die Story kündigt sie an (`ferry` im Gesamtzustand). Ihr Bordsystem antwortet unter `/ferry` und gibt nur die Passagierliste heraus. Sie dockt an einer Schleuse aus Code an, Passagiere ziehen in ihre Kojen; wer zurück an Bord geht, verschwindet von der Liste und aus seiner Koje.
- **Staubstrom:** Solange er läuft (`dust`), trifft Staub jedes Modul mit belegten Kojen, an dem kein Schild hält: 15 Sekunden nachdem es ungeschützt ist, danach alle 30 Sekunden, je 6 % Schaden. Ohne Zufall: eine Lücke von zwei Minuten kostet immer gleich viel.
- **Startzustand:** Habitat `mod-1` und Solarpanel `sol-1` (Kapazität 50), beide `legacy`.
- **Energie:** Solarpanels erzeugen `capacity × health / 100`. Ein Schild braucht `strength / 2` (aufgerundet). Neue oder stärkere Schilde werden abgelehnt, wenn das Budget nicht reicht. Fällt Erzeugung weg, bekommen die ältesten Schilde zuerst Strom, der Rest ist `unpowered`.
- **Meteoritenschauer:** Zeitpunkte, Zahl der Einschläge, Schaden und Ziel ergeben sich allein aus dem Seed. Die Sensoren warnen 10 Minuten Stationszeit vorher. Ziele sind Module und Solarpanels; ein Schild mit Strom am selben Modul fängt den Treffer ab. Bei 0 % ist ein Objekt verloren und verschwindet. Module halten im Prototyp mit mindestens 10 %.
- **Schaden:** Ein Schild nimmt je nach Stärke weniger (Stärke 100 halbiert, Stärke 50 voller Schaden). Provisorien nehmen doppelten Schaden und verschwinden am Ende der Schlafphase.
- **Gefahrenmodus:** `story` (neue Spiele): Am Tag kommen nur Schauer, die die Story plant (mit festen Zielen), nachts die Schauer aus dem Seed, gezählt ab dem Einschlafen. `random` (freies Spiel und alte Spielstände): Schauer aus dem Seed zu jeder Zeit.
- **Schlafphase:** Die Zeit läuft mit Tempo 720, also 8 Stunden in 40 Sekunden. Am Ende steht der Morgenbericht im Logbuch, mit der Zahl der von MIRA neu gebauten Objekte.
- **Abgleich (MIRA):** Ein Skript im Shell-Container führt `tofu apply` auf dem committeten Code aus. Die Welt kennt den Schalter, bekommt vom Skript einen Herzschlag mit dem Zustand des Repos und verbucht jeden Lauf. Geht ein Objekt aus Code verloren, wartet die Uhr bis zu 8 Sekunden auf den Abgleich, damit der nächste Einschlag nicht in die Lücke fällt. Einschalten geht erst, wenn die Story ihn freigibt.
- **Neues Spiel:** setzt Station, Logbuch und Story zurück und zählt `game` hoch. Die Shell sieht das am Herzschlag und archiviert die Dateien des Spielers.
- **Determinismus:** gleicher Seed und gleiche Änderungen zur gleichen Stationszeit ergeben dasselbe Ergebnis, unabhängig von der Schrittweite der Uhr (getestet).

Abstimmung (Abstände, Schaden, Vorwarnzeit) steht in `internal/world/events.go`, `DefaultConfig`. Sie wird im Prototyp nachjustiert.

## HTTP

Alle Antworten sind JSON. Fehler kommen als `{"error": {"code", "summary", "detail", "field"}}`; der Provider macht daraus Diagnosen (`summary` als Titel, `detail` als Text).

| Methode und Pfad | Zweck |
| --- | --- |
| `GET /healthz` | Lebenszeichen |
| `GET /v1/station` | Gesamtzustand: `sim`, `energy`, `objects` |
| `GET /v1/objects?kind=` | alle Objekte, optional nach Art |
| `GET, POST /v1/{modules,solar-arrays,shields,airlocks,berths}` | auflisten, anlegen |
| `GET, PUT, DELETE /v1/{modules,solar-arrays,shields,airlocks,berths}/{id}` | lesen, ändern, abbauen |
| `GET /ferry/v1/manifest` | Bordsystem der Fähre: `passengers`, `cargo`, `docked`. Alles andere unter `/ferry/` lehnt sie ab; `GET /v1/manifest` an der Station verweist auf die Fähre |
| `POST /v1/dev/ferry` | nur mit `DRIFT_DEV=1`: `{"action": "arrive", "passengers": [...]}`, `dock`, `board` mit `name`, `leave`, `dust_on`, `dust_off` |
| `POST /v1/objects/{id}/repair` | von Hand flicken |
| `POST /v1/objects/{id}/adopt` | in Code übernehmen (der Provider ruft das beim Import auf) |
| `GET, POST /v1/sim` | Uhr lesen (mit `warning` und `shower_active`); `{"speed": 60, "paused": false}` setzen |
| `POST /v1/sim/sleep` | Schlafphase, optional `{"hours": 8}` |
| `GET /v1/logbook?after=&limit=` | Logbuch ab einer ID |
| `GET /v1/ws` | WebSocket für das Spiel |
| `GET /v1/story` | Kapitel, Schritt, Aufgabe, Dialog, verbleibende Hinweise; nach dem Kapitel `recap` (was man gelernt hat) |
| `POST /v1/story/signal` | Fakt, den nur das Spiel sieht: `{"name": "device_opened"}` oder `logbook_opened` |
| `POST /v1/story/hint` | nächster Hinweis (passend zur Lage, sonst gestuft: Frage, Werkzeug, Erklärung) |
| `POST /v1/shell/commands` | Befehlszeile aus der Shell: `{"command", "exit", "cwd", "config"}`. Nach `tofu`-Befehlen enthält `config` die OpenTofu-Dateien des Ordners (Pfad → Inhalt); der Codeleser (`internal/coderead`) erkennt daraus, welche Teile von OpenTofu benutzt werden |
| `GET /v1/handbook` | Feldhandbuch: Seiten nach Gruppen, freigeschaltete mit Erklärung und Beispiel aus dem eigenen Code. Eine Seite zählt erst, wenn tofu damit erfolgreich lief |
| `GET, POST /v1/reconcile` | Abgleich lesen, `{"enabled": true}` setzen |
| `POST /v1/reconcile/heartbeat` | Herzschlag des Abgleich-Skripts mit `{"clean", "commits", "head"}`; Antwort mit Schalter, `pending` und `game` |
| `POST /v1/reconcile/runs` | Ergebnis eines Laufs: `{"ok", "skipped", "added", "changed", "destroyed", "message"}` |
| `POST /v1/game/new` | neues Spiel |

Felder beim Anlegen und Ändern: `name` (ohne Angabe die ID), `origin` (Standard `declared`), Modul: `module_kind`, `parent_id`, `port`; Solarpanel: `module_id`, `capacity`; Schild: `module_id`, `strength`. Unbekannte Felder werden abgelehnt. Im laufenden Betrieb änderbar sind nur `name`, `capacity` und `strength`; alles andere verlangt einen Neubau (`requires_replacement`).

Fehler, die ein bestimmtes Feld betreffen, nennen es in `field`; der Provider zeigt die Diagnose dann an diesem Attribut. Fehlercodes: `invalid`, `bad_request`, `not_found`, `module_not_found`, `port_occupied`, `energy_budget_exceeded`, `module_not_empty`, `requires_replacement`, `already_sleeping`, `shower_pending`, `reconcile_locked`.

## Story

`internal/story` führt die Kampagne. Ein Kapitel besteht aus Schritten mit Aufgabe, Sätzen von MIRA, Bedingung und Hinweisen. Weiter geht es nur, wenn der echte Zustand es sagt: Objekte in der Welt, Logbuch, Befehle aus der Shell, Signale vom Spiel. Texte enthalten Platzhalter für Tasten (`{key:device}`, `{key:use}`, `{key:build}`, `{key:hint}`, `{key:log}`, `{key:move}`), die das Spiel ersetzt. Kapitel 1 steht in `chapter1.go`.

Beispiel:

```bash
curl -s -X POST localhost:8080/v1/shields -d '{"name":"habitat","module_id":"mod-1","strength":80}'
```

## WebSocket

`/v1/ws` sendet nur, das Spiel schickt nichts zurück. Jede Nachricht ist ein JSON-Objekt:

- `{"type": "snapshot", "state": {...}}`: gleich nach dem Verbinden und danach höchstens alle 100 ms, wenn sich etwas geändert hat.
- `{"type": "story", "story": {...}}`: Stand der Story, beim Verbinden und bei jeder Änderung.
- `{"type": "reset"}`: ein neues Spiel hat begonnen.
- `{"type": "log", "entry": {...}}`: jeder neue Logbucheintrag, sofort und in Reihenfolge. Treffer haben `type: "hit"` und in `data` das Ziel (`target`), das getroffene Objekt (`struck`), `damage`, `health` und gegebenenfalls `destroyed`. Daran hängt das Spiel seine Effekte.

## Tests

```bash
go test -race ./...
```
