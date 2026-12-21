# Regeln für Agenten in diesem Repo

Lies zuerst [`docs/konzept.md`](docs/konzept.md) ganz, besonders „Entscheidungen“, „Technische Architektur“ und „Prototyp: Der erste Schild“. Die beiden Diagramme fehlen im Markdown; den Inhalt beschreibt der Text drumherum.

## Feste Entscheidungen (nicht neu diskutieren)

- **Godot 4** (4.3+). Das Spiel ist zum Selbstspielen gedacht, nicht fürs Web.
- **Bordkonsole:** eingebautes Terminal und Code-Editor im Spiel. Terminal über **GodotXterm 4.x** (Stand 17.12.2026: v4.0.3 vom 19.02.2026, Godot 4.3+, Linux/macOS/Windows, ARM seit v4.0.2). Das `Terminal`-Element hat `write()` und das Signal `data_sent`; das Addon bringt das Beispiel `examples/socat_terminal` mit.
- **Shell im Container** mit `tofu`, `kubectl` und `git`. Das Terminal verbindet sich per TCP mit einer PTY im Container (`socat ... exec:bash,pty,...`). Auf dem Rechner des Spielers wird kein natives PTY gebraucht.
- **Welt-API in Go** als einziger Ort mit Spiellogik: HTTP für den Provider, WebSocket für den Godot-Client, SQLite für den Zustand.
- **Eigener OpenTofu-Provider `drift/station`** mit dem Terraform Plugin Framework in Go.
- **Hinweise lokal und regelbasiert**, ohne Claude oder einen anderen Online-Dienst im Spiel.
- **Kein Mehrspieler** vorerst.
- **Zufall:** Bau- und Reparaturszenarien deterministisch. Zufall nur in Ernstfällen und in der Schlafphase, immer mit Seed und mit Vorwarnzeit durch Sensoren.
- **Alles kostenlos und lokal:** keine kostenpflichtigen Werkzeuge (deshalb kein Aseprite), keine Verbindung zu einer echten Cloud.
- **Das Spiel lügt nie über die Werkzeuge:** Es baut sie nicht nach, es benutzt sie.

## Pixel-Art-Pipeline

Pixel-Art wird per Code gezeichnet, **ohne Abhängigkeiten**: reines Python, PNGs werden über `zlib` und `struct` selbst geschrieben.

- Eine feste Palette, die alle Assets teilen: `tools/pixelart/palette.py`. Bausteine (`iso`, Ebenen, `box`, Umriss, PNG) in `tools/pixelart/pxl.py`.
- Sprites fürs Spiel erzeugt `python3 tools/pixelart/make_sprites.py` nach `game/assets/sprites/` (PNG plus `sprites.json` mit Anker, Größe, Bildanzahl). Mit `--preview datei.png` entsteht ein Übersichtsbild zum Ansehen. Erzeugte Dateien werden mit committet.
- Isometrie 2:1 mit Weltkoordinaten: `iso(x, y, z) -> (OX + 2*(x - y), OY + (x + y) - z)`. Alle Objekte liegen im selben Raum.
- Flächen mit 2×2-Pixelblöcken füllen, sonst entstehen Schachbrettlücken.
- Jedes Objekt in eine eigene Ebene; die Außenlinie entsteht danach automatisch (jeder leere Nachbarpixel eines gefüllten Pixels wird Umriss).
- Zeichenreihenfolge von hinten nach vorne.
- Arbeitsweise: rendern, Bild selbst ansehen, nachbessern.
- Sprites für Godot als einzelne PNGs bzw. Sprite-Sheets; Nachbessern von Hand in einem freien Editor (z. B. Pixelorama).
- `docs/stiltest.png` ist die Referenz für den Look.
- **Schrift:** `python3 tools/pixelart/make_font.py` zeichnet die Pixel-Schrift (BMFont: `.fnt` plus `.png`) nach `game/assets/font/`; `--preview datei.png` zeigt Beispielzeilen. Grundhöhe 11 Pixel: Schriftgrößen im Spiel nur als Vielfache von 11 (22 für Text, 33 und 66 für Titel), sonst werden die Pixel ungleich. Statt Umriss gibt es Schatten. Nur das Terminal behält JetBrains Mono (hochauflösend).
- **Ton:** `python3 tools/sound/make_sfx.py` synthetisiert die Soundeffekte (WAV, reines Python, fester Seed) nach `game/assets/sfx/`. Im Spiel spielt sie der Autoload `Sfx` (`game/audio/sfx.gd`). In der Cloud gibt es keine Tonausgabe: Klänge dort nicht als „gehört“ melden.

## Arbeitsweise

- Sprache: Deutsch in Doku, Commits und Gesprächen. Code und Bezeichner auf Englisch.
- Vor größeren Entscheidungen kurz fragen, kleine Dinge selbst entscheiden und nennen.
- Agentisch arbeiten: selbstständig umsetzen, direkt auf `main` committen und pushen. Kleine, in sich lauffähige Commits.
- Commit-Messages auf Deutsch, **ohne** `Co-Authored-By`- oder andere Attributionszeilen.
- Nichts als getestet behaupten, was nicht wirklich ausgeführt wurde. Was in der Cloud nicht prüfbar ist (macOS-Eigenheiten wie Option-Taste, Retina-Schärfe, Trackpad-Gesten), ehrlich sagen und Schritte für den lokalen Test angeben.

## Cloud-Umgebung

- Werkzeuge kommen aus dem Setup-Skript der Cloud-Umgebung „drift“; eine Kopie liegt in `scripts/cloud-setup.sh`. Wer dort etwas ändert, ändert beides.
- Vorhanden: `go`, `python3`, `git`, `vim`, `docker`, `tofu`, `kubectl`, `kind`, `socat`, `sqlite3`, `gdlint`/`gdformat`/`gdparse` (gdtoolkit), `godot` 4.8, `xvfb-run`.
- Erlaubter Zusatz-Host: `pkg-containers.githubusercontent.com` (Image-Daten von ghcr.io).
- Der Docker-Dienst läuft nicht von selbst. Bei Bedarf starten: `scripts/start-docker.sh`.
- Docker-Builds brauchen wegen des Proxys `--network host` und das CA-Bundle `/root/.ccr/ca-bundle.crt` (siehe `/root/.ccr/README.md`).
- **Godot 4.8 läuft in der Cloud** (`godot`, aus dem Setup-Skript, mit GodotXterm). Kein Bildschirm: Spiel unter Xvfb mit Software-Rendering (`gl_compatibility`).
  - **Selbst durchspielen:** `tools/dev/play.sh [ablauf.txt] [ausgabe]` startet das Spiel, arbeitet einen Ablauf ab (`game/dev/drive.gd`: `wait`, `press`, `hold`, `type`, `shot`, `click`, `size`) und legt Screenshots und `godot.log` ab, standardmäßig nach `.play/`. Vorher den Stack starten: `scripts/cloud-stack.sh` (Docker, Images durch den Proxy bauen, `docker compose up`). Beispiel: `game/dev/scenarios/tour.txt`.
  - Nach Änderungen am Spiel: Ablauf spielen, Screenshots ansehen, `godot.log` auf `ERROR`/`SCRIPT ERROR` prüfen (ALSA- und Audio-Meldungen sind in der Cloud normal).
  - `godot --headless --import` stürzt beim Beenden ab (Exit 134), der Import ist dann aber vollständig.
  - GDScript trotzdem mit `gdparse` und `gdlint` prüfen, bevor es committet wird.
  - Szenen (`.tscn`) und Skripte bekommen beim Anlegen eine UID (`tools/dev/godot_uid.py`, für Skripte als `.gd.uid`-Datei), damit Godot beim Öffnen nichts umschreibt.
  - Quelltext von Godot oder GodotXterm zum Nachschlagen: `git clone --depth 1` (funktioniert).
- **`kind` startet hier keinen Cluster:** Der Container nutzt cgroup v1, das Kubelet aktueller Kubernetes-Versionen bricht darauf ab (auch mit `failCgroupV1: false`). Offen, bis Ebene 2 dran ist.
- GitHub: Öffentliche Repos lassen sich per `git clone` lesen, Release-Downloads funktionieren (Stand 18.12.2026), die API für fremde Repos nicht.

## Tests

- Welt-API: `cd world-api && go test -race ./...`. Docker-Build in der Cloud wie bei der Shell mit `--network host`, Proxy-Argument und CA-Secret.
- Provider: `provider/test-e2e.sh` (echtes `tofu` gegen echte Welt-API, ohne Netz).
- Shell der Bordkonsole: `shell/test.sh` baut den Container, startet ihn auf Testports und prüft Handshake, Größenänderung, Farben, Einfügen, `vim`, Werkzeuge (auch `nano`) und `tofu init` mit `drift/station` über TCP, genau wie das Spiel. Der Build braucht den benannten Kontext `provider-src` (macht `test.sh` und `compose.yaml`).
- Story ohne Godot: `python3 shell/test_story.py` spielt Kapitel 1 bis 3 über die echte Konsole und die Welt-API durch, mit echtem `tofu` (Import, Referenzen, `count`, zweiter Provider, `for_each`, `moved`, `create_before_destroy`). Stack muss laufen, startet ein neues Spiel, dauert etwa sechs Minuten.
- Story im Spiel: `tools/dev/play.sh game/dev/scenarios/chapter1.txt` spielt Kapitel 1 in Godot durch (etwa vier Minuten, startet ein neues Spiel über das Menü), danach `chapter2.txt` und `chapter3.txt` (setzen jeweils das Ende des Kapitels davor voraus). Screenshots ansehen, `godot.log` prüfen.
- Provider-Test und Welt-API ohne Story: Mit `DRIFT_DEV=1` steuert `POST /v1/dev/ferry` die Fähre und den Staubstrom (macht `provider/test-e2e.sh`).
