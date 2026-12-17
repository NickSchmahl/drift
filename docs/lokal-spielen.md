# Drift lokal ausprobieren

Claude arbeitet in Cloud-Sessions und pusht direkt auf `main`. Auf deinem Rechner läuft das Spiel. Diese Anleitung sorgt dafür, dass du jeden neuen Stand fast sofort siehst.

## Stand heute

Es gibt noch nichts Spielbares. Was jetzt schon geht: den Stiltest rendern (siehe unten). Die Abschnitte „Ab M1“ und „Ab M2“ gelten, sobald diese Meilensteine aus [`plan.md`](plan.md) fertig sind; diese Anleitung wird dann mit angepasst.

## Einmalig einrichten

1. **Git** und ein Terminal. Unter Windows reicht Git Bash, besser ist WSL.
2. **Godot 4.8** (Standard-Version, nicht .NET) von [godotengine.org](https://godotengine.org/download). Das Konzept verlangt 4.3+, wir entwickeln gegen 4.8.
3. **Docker** (Docker Desktop unter macOS und Windows, Docker Engine unter Linux). Wird ab M1 für die Shell der Bordkonsole gebraucht.
4. Optional: **Python 3** für die Pixel-Art-Pipeline, **Go 1.24+**, falls du Welt-API oder Provider selbst bauen willst.
5. Repo klonen:

   ```bash
   git clone https://github.com/NickSchmahl/drift.git
   ```

6. In Godot einmal einstellen, damit geänderte Dateien ohne Rückfrage neu geladen werden: *Editor → Editoreinstellungen → Texteditor → Verhalten → Dateien → „Skripte bei externer Änderung automatisch neu laden“* einschalten (englisch: *Text Editor → Behavior → Files → Auto Reload Scripts on External Change*).

## Live mitspielen

In einem Terminal im Repo laufen lassen:

```bash
tools/dev/follow-main.sh
```

Das Skript holt alle 20 Sekunden den neuesten Stand von `main` und zeigt die neuen Commits an. Hast du selbst etwas geändert, wartet es, statt etwas zu überschreiben.

Godot merkt geänderte Dateien, sobald das Editorfenster wieder den Fokus bekommt: Skripte werden neu geladen, Bilder neu importiert, bei offenen Szenen fragt Godot nach. Mit **F5** startest du das Spiel, mit **F6** die gerade offene Szene.

## Ab M1: Bordkonsole

```bash
docker compose up -d shell
```

startet die Shell der Bordkonsole im Container. Dann `game/project.godot` in Godot öffnen und mit F5 starten. Das Terminal im Spiel verbindet sich per TCP mit dem Container.

Prüfen für den Technik-Test:

- Farben: `ls --color`, `git log --graph --oneline --color`
- Cursor: blinkt, springt beim Tippen richtig
- `vim`: öffnen, tippen, Pfeiltasten, `:q`

## Ab M2: Welt-API

```bash
docker compose up
```

startet Welt-API und Shell zusammen. Das Spiel verbindet sich automatisch.

## Stiltest rendern

```bash
python3 tools/pixelart/drift_style_test.py docs/stiltest.png
```

## Rückmeldung an Claude

Am meisten hilft ein Screenshot plus ein Satz, was sich falsch anfühlt. Bei Fehlern die Ausgabe aus Godots Bereich „Ausgabe“ bzw. „Debugger“ kopieren. Alles davon kannst du direkt in die Cloud-Session schicken.
