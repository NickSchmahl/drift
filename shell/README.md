# shell

Container der Bordkonsolen-Shell: Ubuntu 24.04 mit `bash`, `git`, `vim`, `tofu` (aus dem offiziellen Image `ghcr.io/opentofu/opentofu`) und `kubectl`. Spieler-Benutzer ist `crew`, Arbeitsverzeichnis `~/station` (Docker-Volume).

## Ports

| Port | Zweck |
| --- | --- |
| 7681 | PTY-Sitzung per `socat`. Erste Zeile vom Client: `DRIFT <token> <cols> <rows>` (wird nicht angezeigt). Ohne diese Zeile startet die Shell nach zwei Sekunden mit Standardgröße, z. B. für `nc`. |
| 7682 | Größenänderungen: Zeilen `<token> <cols> <rows>`. Setzt die Größe des TTYs dieser Sitzung, der Kernel schickt dann `SIGWINCH`. |

`socat` überträgt selbst keine Fenstergröße. Deshalb gibt es Handshake und Port 7682.

## Dateien

- `Dockerfile`: das Image. In der Cloud-Session braucht der Build Proxy und CA-Bundle; `test.sh` erledigt das.
- `bin/console-server`: legt eine leere Station an, startet MIRAs Abgleich und beide Ports.
- `bin/station-seed`: neue Station in `~/station`: Übergabenotiz, MIRAs `main.tf`, `.gitignore` und ein git-Repo als Logbuch (Vorlage in `station-template/`).
- `bin/mira`: die Stations-KI auf der Kommandozeile (`status`, `hint`, `say`, `reconcile on|off`, `log`).
- `bin/mira-reconciler`: Abgleich-Schleife im Hintergrund. Schickt jede Sekunde einen Herzschlag mit dem Zustand des Repos an die Welt-API. Ist der Abgleich an und fehlt etwas, führt sie `tofu apply` auf dem committeten Code aus, aber nur, wenn alle `.tf`-Dateien committet sind. Protokoll in `~/.mira/reconcile.log`. Bei einem neuen Spiel archiviert sie `~/station` nach `~/archiv/` und legt die Station neu an.
- `bin/console-login`: liest den Handshake, setzt die Größe, startet `bash -l`.
- `bin/console-resize`: verarbeitet Größenänderungen.
- `home/.bash_aliases`: Prompt und Begrüßung der Station. Meldet nach jedem Befehl Befehlszeile und Exit-Code an die Welt-API (`/v1/shell/commands`); daraus wählt MIRA Hinweise. Nach `tofu`-Befehlen schickt sie dazu die OpenTofu-Dateien des Ordners mit (`bin/drift-config`), fürs Feldhandbuch (`mira handbuch`).
- `home/.gitconfig`: Name und Adresse der Crew für Commits.
- `test_console.py`: prüft eine laufende Shell über TCP (nur Standardbibliothek).
- `test.sh`: baut, startet auf den Testports 17681/17682 und prüft.
- `test_story.py`: spielt Kapitel 1 ohne Godot durch, gegen den laufenden Stack (startet ein neues Spiel).
