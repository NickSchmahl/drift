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
- `bin/console-server`: startet beide Ports.
- `bin/console-login`: liest den Handshake, setzt die Größe, startet `bash -l`.
- `bin/console-resize`: verarbeitet Größenänderungen.
- `home/.bash_aliases`: Prompt und Begrüßung der Station.
- `test_console.py`: prüft eine laufende Shell über TCP (nur Standardbibliothek).
- `test.sh`: baut, startet auf den Testports 17681/17682 und prüft.
