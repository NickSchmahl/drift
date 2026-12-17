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

Neu anfangen: Datenbank löschen (`rm drift.db*`, bzw. `docker compose down -v`).

## Welt

- **Objekte:** `module`, `solar_array`, `shield`. Jedes hat `origin`: `declared` (aus Code), `provisional` (von Hand gebaut) oder `legacy` (Bestand der Vorgängercrew), dazu `health` (0–100) und den abgeleiteten `status` (`online`, `damaged`, `unpowered`).
- **Startzustand:** Habitat `mod-1` und Solarpanel `sol-1` (Kapazität 50), beide `legacy`.
- **Energie:** Solarpanels erzeugen `capacity × health / 100`. Ein Schild braucht `strength / 2` (aufgerundet). Neue oder stärkere Schilde werden abgelehnt, wenn das Budget nicht reicht. Fällt Erzeugung weg, bekommen die ältesten Schilde zuerst Strom, der Rest ist `unpowered`.
- **Meteoritenschauer:** Zeitpunkte, Zahl der Einschläge, Schaden und Ziel ergeben sich allein aus dem Seed. Die Sensoren warnen 10 Minuten Stationszeit vorher. Ziele sind Module und Solarpanels; ein Schild mit Strom am selben Modul fängt den Treffer ab. Bei 0 % ist ein Objekt verloren und verschwindet. Module halten im Prototyp mit mindestens 10 %.
- **Provisorien** überstehen keinen Treffer und verschwinden am Ende der Schlafphase.
- **Schlafphase:** Die Zeit läuft mit Tempo 1200, also 8 Stunden in 24 Sekunden. Am Ende steht der Morgenbericht im Logbuch.
- **Determinismus:** gleicher Seed und gleiche Änderungen zur gleichen Stationszeit ergeben dasselbe Ergebnis, unabhängig von der Schrittweite der Uhr (getestet).

Abstimmung (Abstände, Schaden, Vorwarnzeit) steht in `internal/world/events.go`, `DefaultConfig`. Sie wird im Prototyp nachjustiert.

## HTTP

Alle Antworten sind JSON. Fehler kommen als `{"error": {"code", "summary", "detail", "field"}}`; der Provider macht daraus Diagnosen (`summary` als Titel, `detail` als Text).

| Methode und Pfad | Zweck |
| --- | --- |
| `GET /healthz` | Lebenszeichen |
| `GET /v1/station` | Gesamtzustand: `sim`, `energy`, `objects` |
| `GET /v1/objects?kind=` | alle Objekte, optional nach Art |
| `GET, POST /v1/{modules,solar-arrays,shields}` | auflisten, anlegen |
| `GET, PUT, DELETE /v1/{modules,solar-arrays,shields}/{id}` | lesen, ändern, abbauen |
| `POST /v1/objects/{id}/repair` | von Hand flicken |
| `POST /v1/objects/{id}/adopt` | in Code übernehmen (der Provider ruft das beim Import auf) |
| `GET, POST /v1/sim` | Uhr lesen (mit `warning` und `shower_active`); `{"speed": 60, "paused": false}` setzen |
| `POST /v1/sim/sleep` | Schlafphase, optional `{"hours": 8}` |
| `GET /v1/logbook?after=&limit=` | Logbuch ab einer ID |
| `GET /v1/ws` | WebSocket für das Spiel |

Felder beim Anlegen und Ändern: `name` (ohne Angabe die ID), `origin` (Standard `declared`), Modul: `module_kind`, `parent_id`, `port`; Solarpanel: `module_id`, `capacity`; Schild: `module_id`, `strength`. Unbekannte Felder werden abgelehnt. Im laufenden Betrieb änderbar sind nur `name`, `capacity` und `strength`; alles andere verlangt einen Neubau (`requires_replacement`).

Fehler, die ein bestimmtes Feld betreffen, nennen es in `field`; der Provider zeigt die Diagnose dann an diesem Attribut. Fehlercodes: `invalid`, `bad_request`, `not_found`, `module_not_found`, `port_occupied`, `energy_budget_exceeded`, `module_not_empty`, `requires_replacement`, `already_sleeping`.

Beispiel:

```bash
curl -s -X POST localhost:8080/v1/shields -d '{"name":"habitat","module_id":"mod-1","strength":80}'
```

## WebSocket

`/v1/ws` sendet nur, das Spiel schickt nichts zurück. Jede Nachricht ist ein JSON-Objekt:

- `{"type": "snapshot", "state": {...}}`: gleich nach dem Verbinden und danach höchstens alle 100 ms, wenn sich etwas geändert hat.
- `{"type": "log", "entry": {...}}`: jeder neue Logbucheintrag, sofort und in Reihenfolge. Treffer haben `type: "hit"` und in `data` das Ziel (`target`), das getroffene Objekt (`struck`), `damage`, `health` und gegebenenfalls `destroyed`. Daran hängt das Spiel seine Effekte.

## Tests

```bash
go test -race ./...
```
