# game

Godot-4-Projekt (entwickelt gegen 4.8, mindestens 4.3). Zeigt ausschließlich den Zustand der Welt-API an; Spiellogik gehört in `world-api/`.

## Aufbau

- `boot/`: Startszene. Prüft, ob GodotXterm geladen ist, und wechselt dann zu `main/`.
- `main/`: die Station über das ganze Fenster, darüber das Handgerät, darüber die Fenster (Menü, Logbuch, Bauwerkzeug, Rückfragen).
- `main/main.gd`: setzt alles zusammen. Verteilt Snapshots und Story-Stand, schickt Signale an die Story (`device_opened`, `logbook_opened`), hält die Stationszeit an, solange das Menü offen ist, und entscheidet, wer die Eingabe bekommt: Gerät, ein Fenster oder die Figur.
- `device/`: das Handgerät mit der Bordkonsole. Pixel-Art-Rahmen als Nine-Patch, gleitet mit F1 / ⌘T / Strg+Umschalt+T ins Bild; F2 wechselt zwischen Seite und Vollbild. Statusleiste und Warnleuchte im Rahmen.
  - **Scharfe Schrift:** GodotXterm zeichnet Text in eine eigene Fläche in Größe des Terminals und dann als Bild. Bei Retina würde das vergrößert und unscharf. Das Gerät verkleinert die Konsole deshalb um den Fensterfaktor f (`scale = 1/f`), vergrößert Schrift und Abstände um f (`console.gd`, `set_pixel_scale`) und schaltet `oversampling_with_scale` ein. So wird 1:1 in Bildschirmpixeln gezeichnet.
- `station/`: die Stationsansicht.
  - `world_link.gd`: WebSocket zur Welt-API (`/v1/ws`), meldet Snapshots, Logbucheinträge, Story-Stand und neues Spiel.
  - `world_api.gd`: die Gegenrichtung, HTTP-Anfragen an die Welt-API (Flicken, Bauen, Schlafen, Hinweis, neues Spiel). Fehlertexte kommen aus der Antwort der API.
  - `interactions.gd`: was die Figur gerade tun kann (Koje, Flicken, Bauen). Fragt die Ansicht, wo die Figur steht (`current_module`, `objects_in`, `at_bunk`).
  - `station_view.gd`: isometrische Anordnung und Effekte. Module auf einem Raster (Abstand 26 Welteinheiten), Kinder am Port des Elternmoduls, dazwischen Gänge; Panels an den Modulecken; Schilde als Blase. Treffer (`hit` im Logbuch) fliegen als Meteorit ein.
  - `player.gd`: die Spielfigur. Bewegung in Weltkoordinaten, fragt `StationView.can_walk`. Mit gezücktem Gerät steht sie still.
  - Schnittansicht: Module und Gänge haben eine zweite, aufgeschnittene Fassung (`*_cut`). Für den Raum der Figur wird sie statt der Außenansicht gezeigt. Die Figur wird nach dem Boden ihres Raums und vor allem weiter vorne einsortiert.
  - `station_panel.gd`: Anzeige für Uhr, Energie, Warnung, Logbuch, Aufgabe, MIRA und die Aktionsanzeige über dem Kopf der Figur; Zoom über `stretch_shrink` des `SubViewportContainer`.
- `story/`: Aufgabenbox (`objective_box`), MIRAs Dialogkasten (`mira_dialogue`, merkt sich je Spiel in `user://progress.cfg`, was schon gezeigt wurde) und `story_text.gd` (Tasten einsetzen, `Befehle` hervorheben). Die Texte selbst kommen aus der Welt-API.
- `ui/`: Tastenbelegung (`controls.gd`, einzige Stelle dafür; ersetzt die `{key:...}`-Platzhalter der Story), Thema (`theme.tres`), Fenster als `Modal` (Menü, Bauwerkzeug, Logbuch, Rückfrage, Abschlusskarte), Schlafphase, Banner.
  - `station_sprites.gd`: lädt Sprites und `sprites.json` (Anker, Größe, Bildanzahl).
- `assets/sprites/`: erzeugt von `tools/pixelart/make_sprites.py`, nicht von Hand ändern (sonst überschreibt es der nächste Lauf).
- `console/`: die Bordkonsole. Ein GodotXterm-`Terminal`, verbunden per TCP mit der Shell im Container (`shell/`).
  - Port 7681: PTY-Sitzung. Die erste Zeile ist der Handshake `DRIFT <token> <cols> <rows>`; die Shell zeigt ihn nicht an.
  - Port 7682: Größenänderungen als Zeilen `<token> <cols> <rows>`.
  - Bei Verbindungsverlust wird alle zwei Sekunden neu verbunden.

## Selbst durchspielen

`tools/dev/play.sh [ablauf.txt] [ausgabe]` startet das Spiel, arbeitet einen Ablauf aus `dev/scenarios/` ab und legt Screenshots ab (`dev/drive.gd`). `dev/scenarios/chapter1.txt` spielt Kapitel 1 komplett, wie ein Mensch es spielen würde (etwa vier Minuten, braucht den laufenden Stack).

## Einrichten

GodotXterm ist nicht im Repo (Binärdateien). Installation: `tools/dev/install-godot-xterm.sh` im Repo-Root. Mehr in [`docs/lokal-spielen.md`](../docs/lokal-spielen.md).

## Regeln

- Neue Szenen und Skripte bekommen beim Anlegen eine UID (`python3 tools/dev/godot_uid.py`), Skripte zusätzlich eine `.gd.uid`-Datei.
- GDScript vor dem Commit mit `gdparse`, `gdlint` und `gdformat --check` prüfen.
- Pixel-Art: Texturfilter steht projektweit auf „Nearest“.
