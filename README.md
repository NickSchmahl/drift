# Drift

Ein isometrisches Pixel-Art-Lernspiel auf einer Raumstation, in dem nur überlebt, was als Code deklariert ist. Man lernt OpenTofu, Kubernetes, Git und Betrieb mit echten Werkzeugen: echtes HCL und YAML, echtes `tofu` und `kubectl`, echte Logs. Das Spiel simuliert nichts, es macht nur sichtbar, was die Werkzeuge bewirken.

Privates Lern- und Spaßprojekt.

- [Konzept](docs/konzept.md): das vollständige Game-Design
- [Plan](docs/plan.md): Meilensteine und neue Ideen
- [Lokal spielen](docs/lokal-spielen.md): wie man jeden neuen Stand sofort ausprobiert

![Stiltest](docs/stiltest.png)

## Aufbau

| Verzeichnis | Inhalt |
| --- | --- |
| `world-api/` | Welt-API in Go: einziger Ort mit Spiellogik. HTTP für den Provider, WebSocket für den Client, SQLite für den Zustand. |
| `provider/` | OpenTofu-Provider `drift/station` (Terraform Plugin Framework, Go). |
| `game/` | Godot-4-Projekt: isometrische Station und Bordkonsole (GodotXterm + CodeEdit). |
| `shell/` | Container der Bordkonsolen-Shell mit `tofu`, `kubectl`, `git`, per `socat` als PTY über TCP erreichbar. |
| `scripts/` | Hilfsskripte für die Cloud-Umgebung. |
| `tools/dev/` | Hilfsskripte fürs lokale Spielen. |
| `tools/pixelart/` | Pixel-Art-Pipeline in reinem Python, ohne Abhängigkeiten. |
| `docs/` | Konzept, Stiltest und weitere Doku. |

## Stand

M1 bis M5 stehen: Die Bordkonsole verbindet ein Terminal im Spiel mit einer echten Shell im Container, die Welt-API lässt die Station mit Meteoritenschauern, Energie, Schlafphase und Logbuch laufen, mit dem Provider `drift/station` baut man sie per `tofu apply`, und im Spiel sieht man sie als isometrische Pixel-Art. M5 ist gebaut: Kapitel 1 „Der erste Schild“ mit Menü, Aufgaben, der Stations-KI MIRA, Hinweisen, Bauen, Flicken, Schlafen und Logbuch. Dazu Kapitel 2 „Das Labor“ (Referenzen, `count`, Energiebudget), Pixel-Schrift, Logo und Ton. Als Nächstes: Spieltest, dann M6. Ausprobieren: [Lokal spielen](docs/lokal-spielen.md).

## Stiltest neu rendern

```bash
python3 tools/pixelart/drift_style_test.py docs/stiltest.png
```
