# Drift lokal ausprobieren

Claude arbeitet in Cloud-Sessions und pusht direkt auf `main`. Auf deinem Rechner läuft das Spiel. Diese Anleitung sorgt dafür, dass du jeden neuen Stand fast sofort siehst.

## Stand heute

M1 bis M4 sind da. Das Fenster zeigt die Station in isometrischer Pixel-Art. Die Bordkonsole ist ein Handgerät, das du mit F1 (macOS auch ⌘T) herausholst und wieder wegsteckst. Darin läuft eine echte Shell. Was du dort mit `tofu` baust, erscheint in der Station. Treffer, Provisorien und Schäden sieht man. Eine Spielführung gibt es noch nicht, die kommt mit M5.

## Einmalig einrichten

1. **Git** und ein Terminal. Unter Windows reicht Git Bash, besser ist WSL.
2. **Godot 4.8** (Standard-Version, nicht .NET) von [godotengine.org](https://godotengine.org/download). Das Konzept verlangt 4.3+, wir entwickeln gegen 4.8.
3. **Docker** (Docker Desktop unter macOS und Windows, Docker Engine unter Linux). Wird ab M1 für die Shell der Bordkonsole gebraucht.
4. Optional: **Python 3** für die Pixel-Art-Pipeline, **Go 1.24+**, falls du Welt-API oder Provider selbst bauen willst.
5. Repo klonen:

   ```bash
   git clone https://github.com/NickSchmahl/drift.git
   ```

6. Terminal-Addon installieren (die Binärdateien liegen nicht im Repo):

   ```bash
   tools/dev/install-godot-xterm.sh
   ```

   Alternativ in Godot über *AssetLib → „GodotXterm“* installieren, dabei „Ignore asset root“ abwählen.

7. In Godot einmal einstellen, damit geänderte Dateien ohne Rückfrage neu geladen werden: *Editor → Editoreinstellungen → Texteditor → Verhalten → Dateien → „Skripte bei externer Änderung automatisch neu laden“* einschalten (englisch: *Text Editor → Behavior → Files → Auto Reload Scripts on External Change*).

## Live mitspielen

In einem Terminal im Repo laufen lassen:

```bash
tools/dev/follow-main.sh
```

Das Skript holt alle 20 Sekunden den neuesten Stand von `main` und zeigt die neuen Commits an. Hast du selbst etwas geändert, wartet es, statt etwas zu überschreiben.

Godot merkt geänderte Dateien, sobald das Editorfenster wieder den Fokus bekommt: Skripte werden neu geladen, Bilder neu importiert, bei offenen Szenen fragt Godot nach. Gestartet wird das Spiel mit dem **Play-Knopf ▶ oben rechts** im Editor. Tastenkürzel: **F5** unter Windows und Linux, **Cmd+B** unter macOS (dort macht F5 nichts).

## Bordkonsole starten (M1)

1. Container bauen und starten (das erste Mal dauert es ein paar Minuten):

   ```bash
   docker compose up -d --build
   ```

2. Optional prüfen, ob die Shell antwortet, ganz ohne Godot:

   ```bash
   python3 shell/test_console.py
   ```

   Am Ende sollte „18/18 Pruefungen bestanden“ stehen.

3. Projekt in Godot öffnen: im Projektmanager auf **Importieren**, dann `game/project.godot` im Repo auswählen. Wichtig ist der Ordner `game/`, nicht der Repo-Ordner selbst.
4. Starten mit **▶ oben rechts** (oder F5 unter Windows/Linux, Cmd+B unter macOS). Oben rechts im Spiel steht der Verbindungsstatus. Wenn der Container nicht läuft, versucht das Spiel es alle zwei Sekunden erneut.

Godot 4.8 zeigt das laufende Spiel im Editor-Reiter **Game**. Damit Tastatur und Maus beim Spiel ankommen, in dessen Werkzeugleiste den Modus **Input** wählen (nicht 2D oder 3D, die wählen Knoten aus). Dann einmal ins Terminal klicken. **Eigenes Fenster (empfohlen):** Im Game-Reiter rechts in der Werkzeugleiste sitzen drei Fenster-Symbole. Sie legen fest, wie das Spiel beim *nächsten* Start läuft: das erste eingebettet, das zweite in einem schwebenden Fenster mit Godot-Werkzeugleiste, das dritte in einem ganz eigenen Fenster. Das dritte anklicken, dann ▶. Das Fenster lässt sich frei verschieben und an den Rändern größer ziehen. Dauerhaft für alle Projekte: *Editor → Editoreinstellungen → Run → Window Placement → Game Embed Mode* auf *Disabled*.

Am schärfsten ist die Konsole in einem eigenen Fenster. Eingebettet zeichnet Godot das Spiel in 1280×720 und verkleinert es auf die Fläche des Game-Reiters. Wie es in die Fläche passt, steht im Menü hinter dem Pfeil ⌄ ganz rechts (*Fixed Size*, *Keep Aspect Ratio*, *Stretch to Fit*). Auf Retina-Bildschirmen macht das Spiel sein eigenes Fenster passend größer, aber nur beim Start über ▶ (Projekt starten), nicht beim Start einer einzelnen Szene.

Fehlt das Addon oder hat Godot es noch nicht geladen, zeigt das Spielfenster einen Hinweis statt der Konsole. Nach der Installation des Addons den Editor einmal neu starten (*Projekt → Projekt neu laden*).

### Kopieren und Einfügen

- macOS: **Cmd+C** kopiert die Markierung, **Cmd+V** fügt ein.
- Windows und Linux: **Strg+Umschalt+C** und **Strg+Umschalt+V**. Strg+C bleibt der Abbruch für die Shell.
- Zurückscrollen: Mausrad oder Wischen auf dem Trackpad, mit Alt fünfmal so schnell. Jede Taste springt wieder nach unten.


**Sonderzeichen mit Option (macOS):** Option+8 `{`, Option+9 `}`, Option+7 `|`, Option+L `@` und so weiter kommen als Zeichen in der Shell an, wie in Terminal.app. Option als Meta-Taste (etwa Option+B in bash) gibt es deshalb vorerst nicht.
### Was du prüfen sollst (Kriterium aus dem Konzept)

- **Farben:** Der Prompt ist farbig. Außerdem `ls --color` und `git log --graph --oneline --color` ausprobieren.
- **Cursor:** blinkt und steht beim Tippen an der richtigen Stelle, auch nach Pfeiltasten und Backspace.
- **vim:** `vim test.txt` öffnen, `i`, tippen, `Esc`, `:wq`. Danach muss die Shell wieder sauber dastehen.
- **Fenstergröße:** Fenster größer und kleiner ziehen. Oben rechts ändert sich die Größe, und ein offenes `vim` passt sich an.
- **Umlaute:** `echo Größe` tippen.

Schick mir, was davon nicht klappt, am besten mit Screenshot.

### Bekannte Grenzen

- Die Shell hat keine Anmeldung. Sie lauscht deshalb nur auf `127.0.0.1`.
- Dateien in `~/station` liegen in einem Docker-Volume und überleben einen Neustart des Containers. Alles andere im Container nicht. Alles zurücksetzen: `docker compose down -v`.

## Welt-API (M2)

`docker compose up -d --build` startet jetzt Welt-API und Shell zusammen. Das Spiel zeigt die Station noch nicht an (kommt mit M4), aber du kannst der Welt schon zuschauen:

```bash
curl -s localhost:8080/v1/station
```

```bash
curl -s "localhost:8080/v1/logbook?limit=50"
```

In der Bordkonsole ist die Welt-API unter `$DRIFT_API` erreichbar, zum Beispiel:

```bash
curl -s -X POST $DRIFT_API/v1/shields -d '{"name":"habitat","module_id":"mod-1","strength":80}'
```

```bash
curl -s -X POST $DRIFT_API/v1/sim/sleep
```

Nach etwa 25 Sekunden steht der Morgenbericht im Logbuch. Alle Endpunkte stehen in [`world-api/README.md`](../world-api/README.md). Station zurücksetzen: `docker compose down -v`.

## Station im Bild (M4)

Das Spiel zeigt die Station über das ganze Fenster. Die Konsole steckt im Handgerät:

- **Gerät holen und wegstecken:** F1, auf macOS auch ⌘T, sonst Strg+Umschalt+T. Ist das Gerät weggesteckt, holt es auch Tab hervor. Escape bleibt beim Terminal, wegen vim. `exit` in der Shell steckt das Gerät ebenfalls weg; beim nächsten Herausholen wartet eine frische Sitzung.
- **Seite oder Vollbild:** F2, auf macOS auch ⌘⇧T. An der Seite bleibt die Station links sichtbar, im Vollbild hat die Konsole fast den ganzen Platz.
- Unten im Rahmen steht eine Statusleiste mit Zeit, Energie und Warnungen. Oben rechts blinkt eine Leuchte, wenn ein Schauer kommt oder läuft.
- Die Konsole zeichnet in voller Bildschirmauflösung, auch auf Retina.

Die Station holt ihren Zustand per WebSocket von der Welt-API (`ws://127.0.0.1:8080/v1/ws`, über `DRIFT_API` änderbar). Ohne laufende Welt-API steht oben rechts „keine Welt-API“, und das Spiel verbindet sich alle zwei Sekunden neu.

- **Gehen:** WASD oder Pfeiltasten, bildschirmbezogen (oben ist oben). Die Figur startet im ältesten Modul. Der Raum, in dem sie steht, wird aufgeschnitten gezeigt, mit Einrichtung je nach Modulart. Begehbar sind das Innere der Module und die Gänge. Hat die Figur das Gerät gezückt, bleibt sie stehen und hält es in der Hand.
- **Zoom:** Mausrad oder Pinch auf dem Trackpad über der Station (nicht über dem Gerät), in ganzen Stufen 1× bis 4×.
- **Oben:** Stationszeit (T+ Stunden:Minuten seit Beginn), Tempo oder Schlafphase, Energie (erzeugt / gebraucht, rot bei Mangel).
- **Warnung:** gelb, wenn die Sensoren einen Schauer sehen, mit Countdown; rot blinkend, solange er läuft.
- **Unten:** die letzten Logbucheinträge.
- **Was man sieht:** Bestand der Vorgängercrew hat einen leicht vergilbten Ton. Provisorien flackern. Beschädigte Objekte rauchen ab 50 % Schaden. Ein Schild ohne Strom ist fast unsichtbar. Treffer kommen als Meteorit von oben rechts: auf dem Schild als blaue Welle, sonst als Explosion mit Funken. Zerstörtes verschwindet mit großer Explosion. Während eines Schauers fliegen im Hintergrund weitere Meteoriten vorbei.

Zum Ausprobieren, in der Konsole:

```bash
curl -s -X POST $DRIFT_API/v1/sim -d '{"speed": 600}'
```

Damit kommt der erste Schauer nach etwa zwei Sekunden Echtzeit. Zurück auf normal mit `{"speed": 30}`. Eine ganze Nacht im Zeitraffer: `curl -s -X POST $DRIFT_API/v1/sim/sleep`. Dabei kommen die Einschläge sehr dicht.

Beim ersten Öffnen nach dem Pull importiert Godot die neuen Bilder aus `game/assets/sprites/`. Die dabei entstehenden `.import`-Dateien sind absichtlich nicht im Repo.

**Bitte prüfen und zurückmelden:** Läuft die Figur flüssig, kommt sie durch die Gänge, und stimmt, was vor und hinter ihr gezeichnet wird? Ist die Schrift im Gerät jetzt scharf? Scrollt das Trackpad im Terminal jetzt angenehm? Ist die Pixel-Art scharf (keine verwaschenen oder ungleich breiten Pixel)? Liegen Module, Gänge und Panels richtig übereinander? Fühlen sich die Treffer gut an? Gibt es Fehler im Godot-Bereich „Ausgabe“ oder „Debugger“?

## Station als Code (M3)

In der Bordkonsole gibt es jetzt den Provider `drift/station`. Ein erster Versuch in `~/station`:

```bash
cat > main.tf <<'HCL'
terraform {
  required_providers {
    station = { source = "drift/station" }
  }
}

provider "station" {}

import {
  to = station_module.habitat
  id = "mod-1"
}

resource "station_module" "habitat" {
  name = "habitat"
  kind = "habitat"
}

resource "station_shield" "habitat" {
  module   = station_module.habitat.id
  strength = 80
}
HCL
```

```bash
tofu init && tofu apply
```

Danach `curl -s -X POST $DRIFT_API/v1/sim/sleep` und nach etwa 25 Sekunden `tofu plan`: Wenn ein Meteorit den Schild geholt hat, will OpenTofu ihn neu bauen. Ausprobieren lohnt auch: `strength = 100` mit nur einem Panel, `tofu plan -refresh-only` und `tofu state list`. Alle Ressourcen stehen in [`provider/README.md`](../provider/README.md).

Nach einem `git pull` mit Änderungen am Provider oder an der Shell neu bauen: `docker compose up -d --build`. `tools/dev/follow-main.sh` sagt Bescheid, wenn ein neuer Commit die Container betrifft.

### Woher kommt der Provider?

`drift/station` steht in keiner Registry. Beim Bauen der Shell (`shell/Dockerfile`) wird er aus `provider/` kompiliert und in einen lokalen Provider-Mirror im Image gelegt: `/usr/local/share/drift/providers/registry.opentofu.org/drift/station/0.1.0/linux_<arch>/`. Die Variable `TF_CLI_CONFIG_FILE=/etc/drift/tofurc` sagt `tofu`, dass es `drift/*` nur dort sucht und alles andere wie gewohnt aus dem Netz holt. `tofu init` verhält sich deshalb wie bei einem echten Provider, mit Versionsauswahl und Lockdatei.

Meldet `tofu init` „provider registry registry.opentofu.org does not have a provider named registry.opentofu.org/drift/station“, läuft noch ein Shell-Image ohne Provider. Dann `docker compose up -d --build` und die Konsole neu verbinden (sie verbindet sich von selbst). Prüfen in der Konsole:

```bash
echo $TF_CLI_CONFIG_FILE
```

```bash
ls -R /usr/local/share/drift/providers
```

## Stiltest rendern

```bash
python3 tools/pixelart/drift_style_test.py docs/stiltest.png
```

## Rückmeldung an Claude

Am meisten hilft ein Screenshot plus ein Satz, was sich falsch anfühlt. Bei Fehlern die Ausgabe aus Godots Bereich „Ausgabe“ bzw. „Debugger“ kopieren. Alles davon kannst du direkt in die Cloud-Session schicken.

Claude spielt seit dem 18.12.2026 auch selbst: In der Cloud gibt es Godot 4.8, und `tools/dev/play.sh` spielt einen Ablauf aus `game/dev/scenarios/` ab (Tasten, Laufen, Tippen in der Bordkonsole, Screenshots). Was das nicht abdeckt, sind macOS-Eigenheiten (Option-Taste, Retina-Schärfe, Trackpad); dafür bleibt dein Test lokal wichtig.

Lokal geht das auch, wenn du einen Ablauf nachstellen willst (Godot öffnet dann ein normales Fenster):

```bash
GODOT=/Applications/Godot.app/Contents/MacOS/Godot tools/dev/play.sh game/dev/scenarios/tour.txt
```
