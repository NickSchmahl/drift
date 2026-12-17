# game

Godot-4-Projekt (entwickelt gegen 4.8, mindestens 4.3). Zeigt ausschließlich den Zustand der Welt-API an; Spiellogik gehört in `world-api/`.

## Stand (M1)

- `console/`: die Bordkonsole. Ein GodotXterm-`Terminal`, verbunden per TCP mit der Shell im Container (`shell/`).
  - Port 7681: PTY-Sitzung. Die erste Zeile ist der Handshake `DRIFT <token> <cols> <rows>`; die Shell zeigt ihn nicht an.
  - Port 7682: Größenänderungen als Zeilen `<token> <cols> <rows>`.
  - Bei Verbindungsverlust wird alle zwei Sekunden neu verbunden.

## Einrichten

GodotXterm ist nicht im Repo (Binärdateien). Installation: `tools/dev/install-godot-xterm.sh` im Repo-Root. Mehr in [`docs/lokal-spielen.md`](../docs/lokal-spielen.md).

## Regeln

- Neue Szenen und Skripte bekommen beim Anlegen eine UID (`python3 tools/dev/godot_uid.py`), Skripte zusätzlich eine `.gd.uid`-Datei.
- GDScript vor dem Commit mit `gdparse`, `gdlint` und `gdformat --check` prüfen.
- Pixel-Art: Texturfilter steht projektweit auf „Nearest“.
