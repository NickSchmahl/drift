# Drift – Game-Design-Konzept

Dec 17, 2026 · @Nick

## Vision

Drift ist ein isometrisches Pixel-Art-Spiel auf einer Raumstation, in dem nur überlebt, was als Code deklariert ist. Der Spieler lernt Infrastructure as Code, Kubernetes, Git und Betrieb mit echten Werkzeugen: Er schreibt echtes HCL und YAML, ruft echtes `tofu` und `kubectl` auf und liest echte Logs. Das Spiel macht nur sichtbar, was dabei wirklich passiert.

- **Für wen:** Leute, die viel mit Claude und modernen Plattformen arbeiten und verstehen wollen, was darunter liegt. Grundkenntnisse in Terminal und Editor werden vorausgesetzt.
- **Was es ist:** ein persönliches Lern- und Spaßprojekt, unabhängig von einer konkreten Firmenplattform, darf aber weiter gehen als jede davon.
- **Was es nicht ist:** eine Simulation. Das Spiel lügt nie über das Verhalten der Werkzeuge, weil es sie nicht nachbaut, sondern benutzt.

Der Arbeitstitel spielt mit zwei Bedeutungen: Die Station driftet durchs All, und Konfiguration driftet weg vom deklarierten Zustand.

## Kern-Spielschleife

Die Kernschleife macht den Wert von Automatisierung durch Verlust spürbar: Was nur von Hand existiert, geht beim nächsten Ereignis verloren.

*Diagram: Wer automatisiert, übersteht die Nacht (Kernschleife · 7 Schritte, eine Falle)*

Die Abkürzung von Hand führt in eine Schleife aus Flicken und Treffern. Erst Code und Automatisierung brechen sie auf, und die Schlafphase belohnt das. Jede Runde bringt eine größere Gefahr und ein neues Deck.

## Welt und Look

Der Spieler übernimmt als neue Stationsingenieurin oder neuer Stationsingenieur eine halb verfallene Forschungsstation am Rand eines Asteroidengürtels. Die Vorgängercrew hat alles von Hand gebaut und nichts dokumentiert. Die Station läuft noch, aber niemand weiß genau, warum.

- **Startpunkt:** Man beginnt nie bei null. Es gibt eine bestehende, chaotische Station mit undokumentierten Modulen. Erste Aufgaben sind Bestandsaufnahme und `tofu import`.
- **Look:** isometrische Pixel-Art mit Tiefe (2.5D), Licht und Partikeln: Funken bei Treffern, flackernde Lampen bei Energiemangel, Arbeiter-Drohnen, die zwischen Modulen pendeln.
- **Steuerung:** Die Station wird angeschaut und erkundet, gebaut wird an der Bordkonsole: einem eingebauten Terminal mit Code-Editor im Spiel. Ein Klickbau-Modus existiert bewusst als Versuchung.
- **Figuren:** Die Stations-KI (Hinweisgeberin, Abgleich-Instanz), eine mürrische Crew, die Dinge von Hand ändert, und Funkkontakte von außen mit Aufträgen und Störungen.
- **Ton:** gemütlich-bedrohlich: ruhige Momente beim Bauen, Hektik bei Ereignissen, Erleichterung, wenn die Automatisierung hält.

## Ebene 1: die Station (eigener OpenTofu-Provider)

Die Hardware der Station wird über einen eigenen OpenTofu-Provider `drift/station` verwaltet, der gegen die Welt-API des Spiels spricht. Jede Ressource ist ein sichtbares Objekt in der Welt.

```hcl
resource "station_solar_array" "east" {
  count    = 4
  capacity = 50
}

resource "station_shield" "habitat" {
  module   = station_module.habitat.id
  strength = 80
  power    = station_power_bus.main.id

  lifecycle {
    create_before_destroy = true
  }
}

resource "station_airlock" "dock_a" {
  module = station_module.dock.id

  lifecycle {
    prevent_destroy = true
  }
}
```

### Ressourcenkatalog

| Ressource | Zweck in der Welt | Hängt ab von |
| --- | --- | --- |
| `station_module` | Habitat, Labor, Dock, Lager, Rechenzentrum | Andockpunkt eines anderen Moduls |
| `station_corridor` | Verbindung zweier Module | zwei Module |
| `station_solar_array` | Energieerzeugung | Modul |
| `station_reactor` | Grundlast, riskant bei Überhitzung | Modul, Kühlung |
| `station_power_bus` | Verteilt Energie | Erzeuger |
| `station_shield` | Schutz vor Einschlägen | Modul, Energie |
| `station_airlock` | Zugang, Andocken von Schiffen | Modul |
| `station_sensor_array` | Frühwarnung vor Meteoriten | Energie |
| `station_drone_bay` | Reparatur-Drohnen | Modul, Energie |
| `station_server_rack` | Rechenkapazität für die Systeme (Ebene 2) | Rechenzentrum, Energie |
| `station_antenna` | Funk nach außen | Modul, Energie |

### Welche Tofu-Konzepte die Station lehrt

| Tofu-Konzept | Anlass auf der Station |
| --- | --- |
| Ressourcen, `plan`, `apply` | Erstes Modul andocken |
| Referenzen und Abhängigkeiten | Schild braucht Energie, Energie braucht Panels |
| `count`, `for_each` | Zwölf Solarpanels ohne Copy-Paste |
| Variablen, Outputs | Schildstärke je nach Sektor |
| Module | Bauplan „Habitat“, mehrfach verwendet |
| `create_before_destroy` | Schild tauschen ohne ungeschützte Lücke |
| `prevent_destroy` | Luftschleuse nie versehentlich abreißen |
| `tofu apply -replace` | Beschädigtes Panel gezielt neu bauen |
| `tofu import` | Undokumentiertes Modul der Vorgängercrew oder ein treibendes Wrack übernehmen |
| `state mv`, `moved` | Modul in einen Bauplan umziehen, ohne es abzureißen |
| Drift, `plan -refresh-only` | Einschlag hat die Realität verändert |
| Remote State, Locking | Zweite Schicht, verwaister Lock eines eingeschlafenen Kollegen |
| Provider-Versionen | Ersatzteil-Lieferung mit neuer API-Version |

Fehler gibt der Provider als echte Diagnosen zurück, zum Beispiel: Energiebudget überschritten, Andockpunkt belegt, Modul nicht leer beim Abriss.

## Ebene 2: die Systeme (echte Software im Cluster)

Auf der Station läuft echte Software in einem echten Kubernetes-Cluster (`kind` oder `k3d`). Die Bordsysteme sind kleine, eigens fürs Spiel geschriebene Dienste mit echten Logs, Metriken und Health-Endpunkten. Das Spiel beobachtet den Cluster über die API und stellt jeden Pod als Drohne oder Konsole in der Welt dar.

### Bordsysteme

| Dienst | Aufgabe | Typischer Fehler |
| --- | --- | --- |
| `life-support` | O₂, CO₂, Druck regeln | Hängt sich auf, ohne abzustürzen |
| `telemetry` | Sammelt Sensordaten, Treffer, Energie | Läuft unter Last voll |
| `navigation` | Lage halten, Ausweichmanöver | Braucht eine Konfiguration, die fehlt |
| `comms` | Funk nach außen, Aufträge | Empfängt feindliche Signale |
| `drone-control` | Steuert Reparatur-Drohnen | Braucht Zugriffsrechte, die es nicht hat |
| `cargo` | Lager und Versorgungsschiffe | Datenbank ohne persistentes Volume |
| `entertainment` | Moral der Crew | Frisst Energie, die woanders fehlt |

### Welche Kubernetes-Konzepte die Systeme lehren

| Kubernetes-Konzept | Anlass auf der Station |
| --- | --- |
| Pod, Deployment, ReplicaSet | Ein System läuft, ein abgestürztes kommt von selbst wieder |
| Service, DNS | Systeme finden einander |
| ConfigMap, Secret | Navigationsdaten, Zugangscodes |
| Requests, Limits, ResourceQuota | Energie ist Rechenbudget |
| PriorityClass, Eviction | Bei Energiemangel fliegt `entertainment` zuerst raus |
| Liveness-, Readiness-Probes | `life-support` hängt, niemand merkt es |
| HorizontalPodAutoscaler | Meteoritenschauer, `telemetry` unter Last |
| PersistentVolume | Ladeliste überlebt den Neustart nicht |
| NetworkPolicy | Schotten: kompromittiertes `comms` darf nicht zu `life-support` |
| RBAC, ServiceAccount | `drone-control` darf Drohnen steuern, aber nichts löschen |
| Ingress | Antenne nach außen |
| CRDs, Operator | Eigene Ressource `RepairOrder`, ein Controller arbeitet sie ab |
| Logs, Metriken, Alerts | Prometheus und Grafana als Brückenanzeigen, Alert „O₂ unter Schwellwert“ |
| GitOps | Die Stations-KI gleicht den Cluster laufend mit dem Repo ab |

### Verbindung der Ebenen

Die beiden Ebenen hängen über Ressourcen zusammen: Energie aus Ebene 1 bestimmt das Rechenbudget in Ebene 2. In einer späteren Ausbaustufe fügt `station_server_rack` dem Cluster echte Nodes hinzu, und ein zerstörtes Rack lässt Nodes wegbrechen.

## Gefahren und Ereignisse

Jede Gefahr existiert, um eine bestimmte Technik notwendig zu machen. Was man nicht automatisiert, muss man von Hand flicken, und das hält auf Dauer niemand durch.

| Ereignis | Was passiert | Was dagegen hilft |
| --- | --- | --- |
| Meteoritenschauer | Schilde und Panels werden beschädigt oder zerstört | Deklarierter Zustand + automatischer Abgleich |
| Sonneneruption | Energie bricht ein, Systeme werden verdrängt | Requests, Limits, PriorityClass |
| Strahlungsspitze | Container stürzen ab oder hängen | Deployments, Probes |
| Versorgungsschiff dockt an | Lastspitze bei `cargo` und `telemetry` | Autoscaling |
| Fremdes Signal | `comms` wird kompromittiert | NetworkPolicy, RBAC, vertrauenswürdige Images |
| Crew-Eingriff | NPC ändert etwas von Hand | Drift erkennen, GitOps-Abgleich |
| Ersatzteil-Lieferung | Neue Provider- oder Image-Version mit Breaking Change | Versions-Pinning, Changelogs lesen, Testlauf im Branch |
| Rechenrack fällt aus | Node verschwindet | Mehrere Replikas, Pod-Verteilung |
| Zweite Schicht | Jemand anders arbeitet parallel am Code | Git-Branches, Merge, State-Lock |

### Die Schlafphase

Der Spieler muss regelmäßig schlafen. Das Spiel spult dann acht Stunden Stationszeit im Zeitraffer vor, und Ereignisse laufen ohne Eingriff ab. Am Morgen zeigt das Stationslogbuch, was passiert ist: was die Automatisierung abgefangen hat und was kaputt ist. Das ist die zentrale Lektion: Ein System, das man ständig beaufsichtigen muss, ist kein fertiges System.

Die Ereignisse werden zum Teil zufällig ausgelöst, aber mit einem Seed. Ein Szenario lässt sich deshalb wiederholen, um eine Lösung zu überprüfen.

## Lernpfade und Progression

Die Station wächst Deck für Deck, und jedes Deck schaltet einen Lernpfad frei. Spätere Decks verlangen Techniken aus früheren, sodass sich das Wissen von selbst verknüpft.

| Deck | Lernpfad | Kernfähigkeiten | Abschlussszenario |
| --- | --- | --- | --- |
| 0 – Brücke | Shell und Git | Navigieren, Logs lesen, commit, branch, revert | Ein kaputtes Logbuch per `git bisect` aufklären |
| 1 – Außenhülle | OpenTofu Grundlagen | Ressourcen, plan/apply, Abhängigkeiten | Erste Nacht ohne Schildverlust |
| 2 – Bestand | OpenTofu fortgeschritten | import, state mv, Module, lifecycle | Die Station der Vorgängercrew vollständig in Code überführen |
| 3 – Maschinenraum | Container | Images bauen, Tags, Registry, Schichten | Ein Bordsystem selbst bauen und ausrollen |
| 4 – Rechenzentrum | Kubernetes Grundlagen | Deployments, Services, ConfigMaps, Debugging | `life-support` stabil durch eine Strahlungsspitze bringen |
| 5 – Kommandozentrale | Betrieb und Observability | Probes, Ressourcen, Autoscaling, Alerts | Sonneneruption ohne Ausfall kritischer Systeme |
| 6 – Sicherheitsdeck | Sicherheit | NetworkPolicy, RBAC, Secrets, Image-Herkunft | Feindliches Signal eindämmen |
| 7 – Werft | CI/CD und GitOps | Pipelines, Promotion, automatischer Abgleich | Änderung vom Commit bis in die Station ohne Handgriff |
| 8 – Kern | Alles zusammen | Operatoren, Cluster-Kapazität aus Tofu, Incident-Response | Eine Woche ohne Eingriff überstehen |

Innerhalb eines Decks gibt es drei Szenario-Arten:

1. **Bauen:** etwas Neues als Code aufsetzen.
2. **Reparieren:** eine gezielt kaputt gemachte Umgebung finden und beheben, mit echten Fehlermeldungen.
3. **Ernstfall:** zeitkritisches Ereignis, bei dem die eigene Automatisierung halten muss.

Die Stations-KI gibt gestufte Hinweise: zuerst eine Frage, dann ein Werkzeug (`kubectl describe`, `tofu plan`), zuletzt eine Erklärung, nie direkt die Lösung. Das Hinweissystem läuft vollständig lokal und hängt an keinem KI- oder Online-Dienst. Jedes Szenario bringt seine gestuften Hinweise mit, und die Welt-API wählt sie anhand des echten Zustands aus, etwa der JSON-Ausgabe von tofu plan, der Events im Cluster oder der Zahl der Fehlversuche.

## Achievements, Strafen und Logbuch

### Strafen für Undeklariertes

- Von Hand Gebautes erscheint in der Welt flackernd, als „Provisorium“ markiert.
- Bei der nächsten Gefahr oder spätestens in der Schlafphase verschwindet es.
- Was die Stations-KI im Repo nicht findet, baut sie beim Abgleich zurück, sobald GitOps freigeschaltet ist.
- Ein Secret im Klartext committet lockt einen Datendieb an. Löschen hilft nicht, nur Rotieren.

### Logbuch: Git als Stationsgedächtnis

Das Repo des Spielers ist das Logbuch der Station. Jede Änderung ist ein Eintrag mit Autor und Zeitpunkt.

| Git | Im Spiel |
| --- | --- |
| Commit | Logbucheintrag, Wiederherstellungspunkt |
| Branch | Testumgebung im Simulator, gefahrlos ausprobieren |
| Merge-Konflikt | Zwei Schichten wollen dasselbe Modul umbauen |
| Revert | Fehlerhafte Änderung zurücknehmen, während es brennt |
| `blame`, `bisect` | Herausfinden, welche Änderung das Leck verursacht hat |
| Tag | Bekannt guter Stand vor einem riskanten Umbau |

### Achievements

| Name | Bedingung |
| --- | --- |
| Erster grüner Plan | `tofu plan` ohne Fehler und ohne Überraschung |
| Nichts verloren | Eine Nacht ohne Verlust überstanden |
| Hausmeisterin | 100 % der Station deklariert |
| Archäologe | Fünf Module der Vorgängercrew importiert |
| Zeitreisende | Erster Revert unter Druck |
| Detektiv | Ursache per `git bisect` gefunden |
| RTFM | Lösung über `kubectl explain` oder die Provider-Doku gefunden |
| Schottenbauer | Fremdes Signal hat `life-support` nicht erreicht |
| Schlafwandler | Eine Woche Schlafphasen ohne Eingriff |
| ClickOps-Baron (Anti-Achievement) | Zehn Dinge von Hand gebaut, die der Sturm geholt hat |

## Technische Architektur

Der Spieler arbeitet an der Bordkonsole im Spiel, aber ausschließlich mit echten Werkzeugen. Die Welt-API ist zugleich die „Cloud“ hinter dem Provider und die Beobachterin des Clusters. Der Godot-Client zeigt ausschließlich ihren Zustand an.

*Diagram: Das Spiel zeigt nur, was echte Werkzeuge bewirken (Architektur · Werkzeuge, Welt-API, Cluster, Client)*

Die Welt-API ist der einzige Ort mit Spiellogik: Sie führt den Stationszustand, löst Ereignisse aus und stört bei Bedarf den Cluster, etwa durch gelöschte Pods oder entzogene Ressourcen.

| Baustein | Technik | Begründung |
| --- | --- | --- |
| Welt-API | Go, HTTP für den Provider, WebSocket für den Client, SQLite für den Zustand | Eine Sprache für API, Provider und Bordsysteme |
| Provider `drift/station` | Terraform Plugin Framework (Go), von OpenTofu unterstützt | Echte Diagnosen, echter State, echtes `import` |
| Cluster | `kind`, Bordsysteme als kleine Go-Dienste, Prometheus und Grafana | Echte Kubernetes-API, lokal und wegwerfbar |
| Client | Godot 4, isometrische TileMap, Partikel und Licht; Bordkonsole aus Terminal-Emulator mit PTY (GodotXterm 4.x, per TCP mit einer PTY im Container verbunden) und CodeEdit mit Syntaxhervorhebung für HCL und YAML | Stärkster freier Werkzeugkasten für 2.5D-Pixel-Art |
| Stations-KI | Anfangs ein Loop in der Welt-API, der regelmäßig `tofu apply` aus dem Repo ausführt; ab Deck 7 ein echtes GitOps-Werkzeug wie Argo CD oder Flux | GitOps erst erleben, dann selbst aufbauen |
| Paketierung | Devcontainer oder Docker Compose plus ein Startskript | Ein Befehl bis zur spielbaren Station |

Alles läuft lokal. Es gibt keine Verbindung zu einer echten Cloud oder einem geteilten Cluster.

## Prototyp: Der erste Schild

Der Prototyp testet eine einzige Frage: Fühlt sich der Moment „ich muss nicht mehr selbst flicken“ gut genug an, um ein ganzes Spiel zu tragen?

### Ablauf

1. Die Station besteht aus einem Habitatmodul und einem Solarpanel. Die Stations-KI meldet einen nahenden Meteoritenschauer.
2. Der Spieler baut einen Schild im Klickbau-Modus. Er erscheint als Provisorium.
3. Meteoriten treffen den Schild, er fällt aus. Der Spieler flickt von Hand, der nächste Treffer folgt.
4. Die KI schlägt vor, den Schild als Code zu schreiben. Der Spieler schreibt `station_shield` in HCL, führt `tofu plan` und `tofu apply` aus.
5. Der nächste Treffer zerstört den Schild wieder. Der Spieler lernt, dass Code allein nicht reicht, und schaltet den Abgleich-Loop der KI frei.
6. Schlafphase: acht Stunden Zeitraffer. Der Schild wird mehrfach zerstört und automatisch neu gebaut. Das Logbuch am Morgen zeigt es.

### Umfang

- [ ] Welt-API in Go mit drei Ressourcen: `station_module`, `station_solar_array`, `station_shield`
- [ ] OpenTofu-Provider `drift/station` für diese drei Ressourcen, mit Energie-Prüfung
- [ ] Godot-Szene: ein isometrisches Modul, Panel, Schild, Meteoriten mit Treffereffekt, dazu die Bordkonsole mit eingebautem Terminal
- [ ] Klickbau-Modus für Provisorien
- [ ] Ereignis-Timer mit Seed und Zeitraffer für die Schlafphase
- [ ] Abgleich-Loop der Stations-KI, der regelmäßig tofu apply aus dem Repo ausführt
- [ ] Logbuch-Ansicht am Morgen

Nicht im Prototyp: Kubernetes, Achievements, Hinweissystem. Die Pixel-Art ist von Anfang an eigen, aber zunächst schlicht: ein Modul, ein Panel, ein Schild, Meteoriten, Funken.

### Erfolgskriterium

Der Prototyp ist gelungen, wenn sich die Schlafphase im Schritt 6 nach Belohnung anfühlt und man danach freiwillig ein zweites Objekt als Code anlegen will.

## Offene Fragen und Risiken

### Risiken

| Risiko | Gegenmaßnahme |
| --- | --- |
| Inhalte zu schreiben kostet mehr als die Technik | Festes Szenario-Format (Story, Setup, Prüfung, Hinweise), klein anfangen |
| Grafik und Spielgefühl verschlingen die Zeit | Pixel-Art erst schlicht halten, verfeinert wird, wenn die Kernschleife trägt |
| Wartezeit bei `tofu apply` und Pod-Starts bremst den Spielfluss | Welt-API antwortet sofort, Animationen überbrücken echte Wartezeit |
| Einstieg zu schwer für Leute ohne Terminal-Erfahrung | Deck 0 führt sanft ein, Hinweise gestuft |
| Metaphern passen ab einer Tiefe nicht mehr | In späten Decks bewusst zurückfahren, echte Begriffe in den Vordergrund |
| Lokales Setup (Docker, kind) schreckt ab | Ein Devcontainer oder ein einziges Startskript |

### Entscheidungen

| Thema | Entscheidung |
| --- | --- |
| Engine | Godot 4. Das Spiel ist zum Selbstspielen gedacht, nicht fürs Web. |
| Arbeitsumgebung | Eingebautes Terminal und Code-Editor im Spiel, die Bordkonsole. |
| Shell-Umgebung | Die Shell der Bordkonsole läuft in einem Container mit vorinstalliertem tofu, kubectl und git. Jedes Szenario startet in derselben Umgebung, der Rechner des Spielers bleibt unberührt. |
| Terminal-Technik | GodotXterm 4.x (Godot 4.3+, Linux, macOS, Windows, auch ARM). Das Terminal-Element verbindet sich per TCP mit einer PTY im Container (socat), wie im offiziellen Beispiel des Addons. Ein natives PTY auf dem Rechner ist nicht nötig. |
| Zufall | Bau- und Reparaturszenarien laufen deterministisch. Zufall gibt es nur in Ernstfällen und in der Schlafphase, immer mit Seed und mit Vorwarnzeit durch die Sensoren. Die Dosierung wird im Prototyp abgestimmt. |
| Hinweise | Lokal und regelbasiert, ohne Claude oder anderen Online-Dienst. |
| Mehrspieler | Vorerst nicht. |
| Pixel-Art | Claude zeichnet sie mit einer eigenen, kostenlosen Pipeline per Code (reines Python ohne Abhängigkeiten, nur Standardbibliothek): feste Palette, isometrische Tiles, Sprites, Sprite-Sheets für Animationen. Godot liest die PNGs direkt ein, von Hand nachbessern lässt sich in jedem freien Editor wie Pixelorama. Alles bleibt kostenlos. |

### Noch offen

- **Technik-Test:** Zu Beginn des Prototyps einmal durchspielen, dass die Bordkonsole sich mit der Shell im Container verbindet und Farben, Cursor und vim sauber darstellt.
- **Feinabstimmung Zufall:** Wie viel Vorwarnzeit und wie viele Treffer pro Nacht sich fair anfühlen, zeigt erst das Spielen.
