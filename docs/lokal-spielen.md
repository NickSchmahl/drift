# Drift lokal ausprobieren

Claude arbeitet in Cloud-Sessions und pusht direkt auf `main`. Auf deinem Rechner läuft das Spiel. Diese Anleitung sorgt dafür, dass du jeden neuen Stand fast sofort siehst.

## Stand heute

M1 bis M5 sind da: Kapitel 1 „Der erste Schild“ ist spielbar, mit Menü, Aufgaben, MIRA als Stations-KI, Hinweisen, Bauen, Flicken, Schlafen und Logbuch. Dazu kommt Kapitel 2 „Das Labor“ (Referenzen, `count`, Energiebudget). Alles außer dem Terminal ist jetzt in Pixel-Schrift, das Spiel hat Ton, und es gibt Erfolge (im Menü unter „Erfolge“). Wie es geht, steht gleich unten unter „Kapitel 1 spielen“ und „Kapitel 2 spielen“.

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

## Kapitel 1 spielen (M5)

Nach einem Pull, der Welt-API oder Shell ändert, die Container neu bauen:

```bash
docker compose up -d --build
```

Dann in Godot ▶ (macOS: Cmd+B). Es erscheint das Menü über der Station; solange es offen ist, steht die Stationszeit. **Spiel starten** setzt ein laufendes Spiel fort, **Neues Spiel** fängt von vorn an (die Station wird zurückgesetzt, dein alter Arbeitsordner landet in der Shell unter `~/archiv`). Bei einem alten Spielstand von vor M5 bitte einmal *Neues Spiel*.

Oben links steht die Aufgabe, unten links spricht MIRA, die Stations-KI. Ein Klick auf ihren Kasten zeigt den Text sofort ganz bzw. springt weiter.

| Taste | Was |
|---|---|
| WASD | gehen |
| F1, macOS auch ⌘T | Gerät (Shell) holen und wegstecken |
| F2, macOS auch ⌘⇧T | Gerät an der Seite oder im Vollbild |
| E gedrückt halten | im Modul das schwächste Teil flicken |
| E vor der Koje | schlafen gehen (Kojen: Habitat, Wand links hinten) |
| B | Bauwerkzeug: Notschild ans Modul schweißen |
| H | Hinweis von MIRA, beim nächsten Druck genauer |
| L | Logbuch der Station |
| Esc | Menü und Fenster schließen (im Gerät gehört Esc der Shell) |
| M | Ton an und aus (auch im Menü) |

In der Shell hilft `mira help`. Ungefähre Dauer des Kapitels: 20 bis 40 Minuten, je nachdem, wie viel du ausprobierst. Danach kommt eine Abschlusskarte, und das freie Spiel beginnt (Schauer auch tagsüber).

**Bitte prüfen und zurückmelden:** Weißt du immer, was als Nächstes zu tun ist? Sind die Hinweise zu deutlich oder zu vage? Ist der erste Schauer zu hektisch? Fühlt sich der Morgen nach der Nacht wie eine Belohnung an (das Erfolgskriterium aus dem Konzept)? Liest sich MIRA gut, oder redet sie zu viel? Klappen E, B, H und L auf deiner Tastatur?

## Kapitel 2 spielen

Nach Kapitel 1 bietet die Abschlusskarte **Weiter: Kapitel 2** an; später geht es über das Menü (Esc, dann „Weiter: Kapitel 2 · Das Labor“). Vorher einmal die Container neu bauen (`docker compose up -d --build`), die Welt-API hat sich geändert.

Ein Labor soll ans Habitat. Dafür übernimmst du zuerst das Habitat in den Code (`tofu import`), dockst das Labor mit einer Referenz an (`parent = station_module.habitat.id`), baust vier Solarpanels mit `count`, gibst dem Labor einen eigenen Schild, committest und schaust mit `tofu state list` in den State. Zum Schluss kommt ein schwerer Schauer. Tagsüber kommen während des Kapitels nur die Schauer der Geschichte.

**Bitte prüfen und zurückmelden:**
- **Ton:** Ich kann in der Cloud nichts hören. Sind die Klänge angenehm oder nervig? Sind sie zu laut oder zu leise? Ist das Brummen der Station zu aufdringlich?
- **Schrift:** Ist die Pixel-Schrift auf deinem Bildschirm scharf, mit gleich breiten Pixeln? Die Oberfläche skaliert nur noch ganzzahlig. Kommt dir auf deinem Mac etwas zu klein oder zu groß vor?
- **Kapitel 2:** Ist `count` mit den Hinweisen machbar?
- **Erfolge:** Elf Stück, zwei davon versteckt. Freigeschaltet wird mit einer Einblendung, die Liste steht im Menü. Sind sie zu leicht, zu schwer oder egal?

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

Im freien Spiel (nach Kapitel 1) kommt damit der nächste Schauer nach etwa zwei Sekunden Echtzeit; während des Kapitels kommen tagsüber nur die Schauer der Geschichte. Zurück auf normal mit `{"speed": 30}`. Eine ganze Nacht im Zeitraffer: `curl -s -X POST $DRIFT_API/v1/sim/sleep`. Dabei kommen die Einschläge sehr dicht.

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
