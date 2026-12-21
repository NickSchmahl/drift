# Drift – Alles aus OpenTofu

Stand: 21.12.2026. Vorschlag, noch nicht festgelegt. Lebendes Dokument.

## Ziel

Nicks Wunsch: Im Spiel soll man **jede Art von Block und jedes wichtige Werkzeug von OpenTofu** mindestens einmal sinnvoll benutzen. Für jedes gibt es einen Anlass auf der Station, bei dem es wirklich hilft, und einen Erfolg dafür. Dazu gehören auch Dinge, die man im Alltag selten sieht oder gar nicht kennt.

Der Grundsatz bleibt: Das Spiel lügt nie über die Werkzeuge. Jede Lektion läuft mit echtem `tofu` gegen den echten Provider `drift/station` und die echte Welt-API. Was ein Block tut, zeigt das Werkzeug, nicht das Spiel.

## Was es in OpenTofu 1.13 gibt

Geprüft an der Doku und am Parser von OpenTofu v1.13.12 (der Version im Shell-Container), nicht aus dem Gedächtnis. Mit „neu“ markiert ist, was erst ab 1.11 dazukam, mit „Experiment“, was OpenTofu selbst noch als experimentell führt.

### Blöcke in `.tf`-Dateien

| Block | Wofür |
| --- | --- |
| `terraform` | Einstellungen: `required_version`, `required_providers`, `backend`, `encryption`, `provider_meta`, `experiments` (`cloud` gibt es auch, braucht aber einen echten Dienst) |
| `language` (neu, 1.12) | `compatible_with { opentofu = ">= 1.12" }`, `edition`, `experiments` |
| `provider` | Provider einrichten, mit `alias` mehrfach, seit 1.9 auch mit `for_each` |
| `resource` | Etwas bauen und verwalten |
| `data` | Etwas nur lesen, das schon existiert |
| `ephemeral` (neu, 1.11) | Etwas nur für die Dauer eines Laufs öffnen, nie im State (Zugangscode, Tunnel) |
| `variable` | Eingaben, mit `type`, `default`, `validation`, `sensitive`, `nullable`, `ephemeral`, `deprecated` |
| `locals` | Zwischenwerte benennen |
| `output` | Ergebnisse nach außen geben, mit `sensitive`, `ephemeral`, `precondition`, `deprecated` |
| `module` | Einen Bauplan verwenden, mit `source`, `version`, `count`/`for_each`, `providers` |
| `moved` | Umbenennen und Umziehen, ohne abzureißen |
| `import` | Bestehendes übernehmen, als Block, auch mit `for_each` |
| `removed` | Aus dem Code und State nehmen, ohne zu zerstören (`lifecycle { destroy = false }`) |
| `check` | Dauerprüfungen mit `assert`, optional mit eigenem `data`-Block, warnen statt abbrechen |
| `symbols` (Experiment, 1.13) | Symbol-Bibliothek einbinden (`*.sym.hcl` mit `function`, `typedef`, `values`) |

### In einer Ressource

- **Meta-Argumente:** `count`, `for_each`, `depends_on`, `provider`.
- **`lifecycle`:** `create_before_destroy`, `prevent_destroy`, `ignore_changes`, `replace_triggered_by`, `precondition`, `postcondition`, `enabled` (neu, 1.11, Ersatz für `count = x ? 1 : 0`).
- **`dynamic`-Blöcke** für wiederholte verschachtelte Blöcke.
- **`provisioner`** (`local-exec`, `file`, `remote-exec`) und `connection`. Die Doku nennt sie selbst den letzten Ausweg.
- **Write-only-Attribute** (neu, 1.11): Werte, die zum Provider gehen, aber nie im State landen.
- **Eingebaut:** `terraform_data` (Ressource ohne Provider, für Auslöser und Zwischenwerte), `terraform_remote_state` (State eines anderen Projekts lesen).

### Ausdrücke

Referenzen, Bedingungen (`a ? b : c`), `for`-Ausdrücke, Splat (`[*]`), String-Templates mit `%{ for }` und `%{ if }`, Typen (`object`, `map`, `list`, `set`, `tuple`, `optional`), etwa 120 eingebaute Funktionen (darunter `templatefile`, `templatestring`, `try`, `can`, `lookup`, `merge`, `flatten`, `setproduct`, `cidrsubnet`, `jsonencode`, `yamlencode`, `sensitive`, `nonsensitive`, `issensitive`, neu `convert` und die `assume_…`-Funktionen), Provider-Funktionen (`provider::station::name(…)`), frühe Auswertung von Variablen in `backend` und `module.source` (OpenTofu-eigen).

### Dateien

`.tf`, `.tofu` (hat Vorrang vor gleichnamigem `.tf`), `.tf.json` (JSON-Syntax), `*_override.tf` (Override-Dateien), `.tfvars` und `*.auto.tfvars`, `.terraform.lock.hcl` (Lockfile), `*.tftest.hcl` / `*.tofutest.hcl` (Tests), `*.sym.hcl` (Symbol-Bibliotheken, Experiment).

### Tests: `tofu test`

Blöcke `run` (mit `command = plan|apply`, `assert`, `expect_failures`, `module`, `variables`, `plan_options`), `variables`, `provider`, `mock_provider`, `mock_resource`, `mock_data`, `override_resource`, `override_data`, `override_module`.

### State, Backends, Verschlüsselung

Lokaler State, Backends (für uns sinnvoll: `local`, `http` mit Locking, `pg`), Locking und `force-unlock`, Workspaces und `terraform.workspace`, State-Verschlüsselung (`encryption` mit `key_provider "pbkdf2"`, `method "aes_gcm"`, auch für Plan-Dateien, Rollover mit `fallback`).

### Befehle

`init` (`-upgrade`, `-migrate-state`, `-backend-config`), `validate`, `fmt`, `plan` (`-out`, `-refresh-only`, `-destroy`, `-replace`, `-target`, `-exclude`, `-target-file`, `-exclude-file`, `-var`, `-var-file`, `-generate-config-out`, `-lint` als Experiment), `apply`, `destroy`, `show` (`-json`), `output` (`-json`, `-raw`), `console`, `graph`, `state` (`list`, `show`, `mv`, `rm`, `pull`, `push`, `replace-provider`), `import`, `taint`/`untaint` (veraltet, `-replace` ist der Nachfolger), `refresh` (veraltet), `workspace`, `force-unlock`, `providers` (`lock`, `mirror`, `schema -json`), `get`, `test`, `metadata functions`, `version`.

## Was das Spiel heute schon lehrt

| Kapitel | Benutzt |
| --- | --- |
| 1 · Der erste Schild | `resource`, `init`, `plan`, `apply`, `tofu import` (Befehl), `git commit` |
| 2 · Das Labor | Referenzen, `count`, `count.index`, Energiediagnose, `tofu state list`, nochmal `import` |

Der Provider hat drei Ressourcen (`station_module`, `station_solar_array`, `station_shield`), keine Data Sources, keine Funktionen. Gemessen am Inventar oben sind das etwa 10 % von dem, was es gibt.

## Wie das Spiel sieht, was man benutzt

Heute sieht die Welt-API zwei Dinge: die Befehlszeilen mit Exit-Code (die Shell meldet sie) und die Aufrufe des Providers. Daraus erkennt sie nicht, ob jemand einen `moved`-Block oder eine `validation` geschrieben hat. Dafür braucht es einen dritten Kanal.

### MIRAs Codeleser

- Nach jedem `tofu`-Befehl meldet die Shell zusätzlich zur Befehlszeile die Konfiguration des Ordners: die Dateien `*.tf`, `*.tofu`, `*.tf.json`, `*.tfvars`, `*.tftest.hcl` und den Lockfile. Das passt zum bestehenden „Die Station hört mit“ und bleibt lokal.
- Die Welt-API zerlegt sie mit `hashicorp/hcl/v2` (dieselbe Bibliothek wie tofu) und leitet **Code-Fakten** ab: welche Blockarten, Meta-Argumente, `lifecycle`-Einträge, Funktionen und Ausdrucksformen vorkommen.
- Dazu `tofu show -json` vom State (lokal, schnell), solange er nicht verschlüsselt ist. Daraus kommen Adressen mit Modulpfad, Data Sources und `terraform_data`.
- **Ein Erfolg zählt erst, wenn es wirkt:** Der Block steht im Code **und** der nächste `plan` oder `apply` läuft durch, oft zusätzlich mit einer sichtbaren Wirkung in der Welt (beim `moved` zum Beispiel: kein Abriss, kein Neubau, die Welt-ID bleibt). So zählt kein abgeschriebenes Beispiel, das nie lief.
- Ausnahme ist Neugier: `tofu console`, `tofu graph` und Ähnliches zählen schon beim ersten erfolgreichen Aufruf.

### Das Feldhandbuch

Jede Funktion aus dem Inventar bekommt eine Seite im **Feldhandbuch** (im Logbuch, Taste L, neuer Reiter). Unbenutzte Seiten sind grau und zeigen nur den Namen und eine Frage („Wie baut man etwas um, ohne es abzureißen?“). Wer die Funktion benutzt, schaltet die Seite frei: kurzer Text von MIRA, ein Beispiel aus dem eigenen Code, ein Link auf die passende Seite der Provider-Doku (`tofu providers schema -json`) und ein Häkchen. Das ist die Sammlung „von allem einmal“, ohne dass jede Seite ein eigener Erfolg sein muss.

Erfolge gibt es dann für jede vollständige Gruppe (siehe unten) und für besondere Momente.

## Was der Provider dafür lernen muss

Viele Lektionen brauchen etwas im Provider, das es noch nicht gibt. Alles im Terraform Plugin Framework (v1.19 im Repo kann Funktionen, Ephemeral Resources und Write-only-Attribute).

| Neu im Provider | Art | Lehrt |
| --- | --- | --- |
| `station_sensor_array`, `station_airlock`, `station_power_bus`, `station_antenna`, `station_drone_bay` | Ressourcen (schon im Konzept) | mehr Abhängigkeiten, `for_each`, `lifecycle` |
| Schild mit verschachtelten `segment`-Blöcken (Richtung, Stärke) | Block in einer Ressource | `dynamic` |
| `data "station_module"`, `data "station_modules"` | Data Sources | Bestehendes lesen statt abtippen |
| `data "station_forecast"` (Meteoritenvorhersage der Sensoren) | Data Source | Code reagiert auf die Welt, `check` mit `data` |
| `data "station_debris"` (Wrackteile im Umkreis) | Data Source | `import` mit `for_each`, `-generate-config-out` |
| `ephemeral "station_dock_code"` (Andock-Code für ein Schiff, gilt nur kurz) | Ephemeral Resource | Geheimnisse ohne State |
| `access_code_wo` an der Luftschleuse | Write-only-Attribut | Geheimnisse ohne State |
| `provider::station::power_for(strength)`, `provider::station::opposite(port)` | Provider-Funktionen | Funktionen aus dem Provider |
| Version `0.2.0` mit Breaking Change (z. B. `capacity` heißt jetzt `output_kw`) | neue Provider-Version im Mirror | Version-Constraints, Lockfile, `init -upgrade` |
| zweiter Endpunkt: die Versorgungsfähre mit eigener Welt-API-Adresse | Provider-Konfiguration | `alias`, `provider = station.ferry`, `for_each` über Provider |

### Was die Welt-API dafür lernen muss

- **Stationsarchiv:** ein `http`-Backend mit Locking (`address`, `lock_address`, `unlock_address`). Damit werden Remote State, Locks und `force-unlock` echt, ohne fremden Dienst. Die zweite Schicht (eine NPC-Kollegin) kann einen Lock halten und einschlafen.
- **Simulator:** eine zweite, abgeschottete Welt je Workspace. Der Provider schickt `terraform.workspace` nicht von selbst mit, also bekommt er ein Attribut `world` (z. B. `world = terraform.workspace`). Im Workspace `sim` treffen Meteoriten nichts Echtes.
- **Bauplan-Archiv:** ein Git-Repo im Shell-Container (`/srv/bauplaene.git`) mit getaggten Modulen. Quelle dann `git::file:///srv/bauplaene.git//habitat?ref=v1.0`. Eine echte Modul-Registry braucht HTTPS mit Hostnamen und eigener CA; das ist möglich, aber erst später.
- **Codeleser** (siehe oben) und **Feldhandbuch** als neue Tabellen neben den Erfolgen.

## Jede Funktion bekommt einen Anlass

Die Kapitelnummern beziehen sich auf den Vorschlag im nächsten Abschnitt. „Seite“ heißt Eintrag im Feldhandbuch, fett gedruckte Namen sind Erfolge.

### Grundlagen (Kapitel 1–2, gibt es schon)

| Funktion | Anlass auf der Station | Kapitel |
| --- | --- | --- |
| `resource`, `plan`, `apply` | Der erste Schild | 1 ✅ |
| `tofu import` (Befehl) | Panel und Habitat der alten Crew | 1, 2 ✅ |
| Referenzen | Labor dockt am Habitat an | 2 ✅ |
| `count` | Vier Panels am Labor | 2 ✅ |
| `state list` | Was verwaltet tofu eigentlich? | 2 ✅ |
| `output` | **Neu in Kapitel 2:** MIRA fragt nach der freien Energie, statt sie im Logbuch zu suchen: `output "spare_power"` | 2 |
| `depends_on` | **Neu in Kapitel 2:** Nach einer Nacht scheitert der Schild am Budget, weil tofu ihn vor dem Panel baut (schon beobachtet, siehe `plan.md` M3) | 2 |
| `fmt`, `validate` | Nebenaufgabe: Die Übergabenotiz der alten Crew enthält schief eingerückten Code | 1 |

### Eingaben und Ausdrücke (Kapitel 3)

| Funktion | Anlass auf der Station |
| --- | --- |
| `variable` mit `default` | Schildstärke je Sektor statt fest im Code |
| `.tfvars`, `*.auto.tfvars`, `-var` | Nachtwerte und Tagwerte: `nacht.tfvars` mit stärkeren Schilden |
| `type` mit `object` und `optional` | Ein Sektor ist `{ strength, panels, port }` |
| `validation` | Wer `strength = 150` einträgt, bekommt eine eigene Fehlermeldung, bevor der Provider etwas sagt |
| `locals` | Energiebudget einmal ausrechnen, an drei Stellen nutzen |
| `for_each` mit Map | Drei Sektoren, je ein Schild. Danach einen Sektor entfernen: Bei `count` würden die anderen umnummeriert, bei `for_each` nicht |
| `for`-Ausdruck, Splat | Output mit allen Schildstärken: `[for s in station_shield.sector : s.strength]`, `station_solar_array.lab[*].health` |
| Bedingung `a ? b : c` | Nachts stärker als tagsüber |
| Funktionen | `sum`, `max`, `ceil` fürs Budget, `lookup` und `merge` für Standardwerte, `format` für Namen |
| `templatefile` | MIRAs Morgenbericht als Vorlage im Repo: Die Antenne funkt einen Text, den man selbst gestaltet |
| `tofu console` | Ausdrücke ausprobieren, bevor sie in den Code kommen |
| `data "station_forecast"` | Die Sensoren sagen einen schweren Schauer vorher, der Code stellt die Schilde danach ein |

### Lebenszyklus (Kapitel 4)

| Funktion | Anlass auf der Station |
| --- | --- |
| `create_before_destroy` | Neuer Schildtyp: Ohne die Option steht das Habitat eine Minute ungeschützt da, ein Meteorit kommt genau dann (deterministisch, angekündigt) |
| `prevent_destroy` | Die Luftschleuse am Dock. MIRA baut eine Falle: Ein Umbau würde sie ersetzen, während jemand draußen ist |
| `ignore_changes` | Die Crew dreht den Schild nachts von Hand hoch. Das ist erlaubt, MIRA soll es nicht jeden Morgen zurückdrehen |
| `replace_triggered_by` | Wird ein Modul ersetzt, muss der Sensor daran neu kalibriert werden |
| `precondition` | Kein Schild an einem Modul ohne Panel |
| `postcondition` | Nach dem Bau muss der Schild `online` sein, sonst Fehler statt stiller Annahme |
| `enabled` (neu) | Die Notbeleuchtung nur, wenn `var.emergency` gesetzt ist. Dazu der Umzug von `count = x ? 1 : 0` auf `enabled`, den tofu selbst übernimmt |
| `-replace` | Ein Panel hat einen Haarriss (`health` 100, aber `status = damaged`), es soll gezielt neu |
| `taint`, `untaint` | Seite im Handbuch: gibt es noch, `-replace` ist besser. Wer `taint` benutzt, bekommt einen Hinweis |
| `-target`, `-exclude` | Während eines Schauers nur den Schild anwenden, nicht den halben Umbau |
| `terraform_data` | Ein Wartungsfenster als Auslöser: `replace_triggered_by = [terraform_data.wartung]` |
| `dynamic` | Schild mit Segmenten je Richtung, aus einer Liste erzeugt |
| `provisioner "local-exec"` | Bewusst als Versuchung: Die alte Crew hat damit die Antenne „eingestellt“. Es läuft nur beim Bau, nie wieder. Lektion: lieber in den Provider |

### Baupläne und Umbau (Kapitel 5)

| Funktion | Anlass auf der Station |
| --- | --- |
| `module` mit lokaler Quelle | Bauplan `habitat`: Modul, Panels, Schild. Ein zweites Habitat für neue Crew |
| Modul-Variablen und -Outputs | Der Bauplan gibt seine ID und freie Energie heraus |
| `for_each` an `module` | Drei Wohnmodule aus einer Map |
| `moved` | Das erste Habitat in den Bauplan umziehen. Ohne `moved` will tofu es abreißen, mit Crew darin |
| `tofu state mv` | Derselbe Umzug von Hand, als Vergleich (Handbuchseite: „geht, steht aber nicht im Code“) |
| Modul aus Git mit `?ref=` | Das Bauplan-Archiv der Basis, Version `v1.0`. Später kommt `v1.1` |
| `tofu get` | Neue Bauplan-Version holen |
| `providers` an `module` | Ein Bauplan baut an der Fähre statt an der Station (setzt Kapitel 7 voraus, Nebenaufgabe) |
| `tofu graph` | Wer hängt an wem? Ausgabe in Graphviz, MIRA zeigt sie als Bild (Neugier-Seite) |

### Bestand und Wirklichkeit (Kapitel 6)

| Funktion | Anlass auf der Station |
| --- | --- |
| `data "station_module"` | Das Dock der alten Crew lesen, ohne es zu übernehmen (es gehört der Hafenbehörde) |
| `data "station_debris"` | Ein Wrackfeld zieht vorbei: fünf brauchbare Teile |
| `import`-Block mit `for_each` | Alle fünf Wrackteile auf einmal übernehmen |
| `plan -generate-config-out` | tofu schreibt die Blöcke für die Wrackteile selbst |
| `removed` mit `destroy = false` | Ein Lagermodul wird an die Fähre übergeben: aus dem eigenen Code nehmen, ohne es zu zerstören |
| `tofu state rm` | Derselbe Schritt von Hand, als Vergleich |
| `plan -refresh-only` | Ein Einschlag hat die Wirklichkeit verändert: erst ansehen, was anders ist, dann entscheiden |
| `check` mit `assert` | „Jedes Modul hat mindestens einen Schild“ als Dauerprüfung, warnt bei jedem Plan |
| `check` mit eigenem `data` | Die Vorhersage prüfen: Warnung, wenn der nächste Schauer stärker ist als der schwächste Schild |
| `state show` | Was weiß tofu über dieses Wrackteil? |

### Zusammenarbeit (Kapitel 7)

| Funktion | Anlass auf der Station |
| --- | --- |
| `backend "http"` | Die zweite Schicht arbeitet am selben Code. Lokaler State reicht nicht mehr: Umzug ins Stationsarchiv |
| `init -migrate-state` | Den bestehenden State mitnehmen |
| Locking, `force-unlock` | Die Kollegin von der Nachtschicht ist mit offenem Lock eingeschlafen. Erst prüfen, wer ihn hält, dann lösen |
| Workspaces, `terraform.workspace` | Simulator: Umbau im Workspace `sim` ausprobieren, dann in `default` |
| `terraform_remote_state` | Das Antennenteam veröffentlicht seine Outputs, der eigene Code liest die Frequenz |
| `tofu test` mit `run` und `assert` | Den Habitat-Bauplan testen, bevor er gebaut wird |
| `mock_provider`, `override_resource` | Test ohne Welt-API: Was macht der Bauplan, wenn ein Panel nur 10 liefert? |
| `expect_failures` | Testen, dass die `validation` wirklich greift |
| `output -json`, `show -json` | MIRAs Abgleich liest Outputs maschinell. Man sieht ihr Skript und baut ein eigenes |

### Provider und Versionen (Kapitel 8)

| Funktion | Anlass auf der Station |
| --- | --- |
| `required_providers` mit `version` | Die Ersatzteil-Lieferung: `drift/station` 0.2 liegt im Mirror |
| Lockfile, `init -upgrade` | Warum hat die Kollegin eine andere Version? Weil sie den Lockfile nicht committet hat |
| Breaking Change lesen | 0.2 benennt `capacity` um. Changelog im Mirror, Upgrade erst im Simulator |
| `required_version`, `language { compatible_with }` | Der Bauplan der Basis verlangt OpenTofu ≥ 1.12 |
| `provider` mit `alias` | Die Versorgungsfähre ist eine eigene „Region“ mit eigener Welt-API-Adresse |
| `provider` mit `for_each` | Zwei Fähren, ein Block |
| Provider-Funktionen | `provider::station::power_for(80)` statt die Formel abzuschreiben |
| `tofu metadata functions`, `providers schema -json` | Seite im Handbuch: Was kann der Provider eigentlich? (Erfolg **RTFM** aus dem Konzept) |
| `state replace-provider` | Die alte Crew hatte einen Provider mit anderem Namen (`legacy/station`) |

### Geheimnisse (Kapitel 9)

| Funktion | Anlass auf der Station |
| --- | --- |
| `sensitive` an `variable` und `output` | Der Zugangscode zur Schleuse taucht im Plan auf. Jetzt nicht mehr |
| `nonsensitive`, `issensitive` | Handbuchseite: wann man das darf |
| Ein Secret im Klartext committet | Aus dem Konzept: lockt einen Datendieb an. Löschen hilft nicht, nur rotieren |
| `encryption` mit `pbkdf2` und `aes_gcm` | Der State enthält den Code trotzdem. Also verschlüsseln. MIRAs Abgleich braucht danach die Passphrase (über eine Umgebungsvariable, nicht im Repo) |
| Schlüsselwechsel mit `fallback` | Die Passphrase ist bekannt geworden |
| `ephemeral "station_dock_code"` | Ein Schiff dockt an, der Code gilt zehn Minuten und steht nie im State |
| `variable` mit `ephemeral = true` | Den Code beim Aufruf übergeben, ohne Spur |
| Write-only-Attribut `access_code_wo` | Den Code an die Schleuse schicken, ohne ihn zu speichern |

### Forschungsaufträge (freiwillig, jederzeit ab Kapitel 3)

Für Dinge, die man im Alltag selten braucht oder nicht kennt. Am Labortisch hängt eine Tafel mit Aufträgen, jeder ist eine kleine, abgeschlossene Aufgabe. Keine davon blockiert die Geschichte.

| Funktion | Auftrag |
| --- | --- |
| JSON-Syntax `.tf.json` | Ein Skript soll Panels erzeugen. Dafür ist JSON gedacht |
| Override-Datei `*_override.tf` | Eine Testeinstellung, ohne die Hauptdatei anzufassen |
| `.tofu`-Dateien | Eine Datei, die nur OpenTofu sieht (Terraform würde die `.tf` nehmen) |
| Frühe Auswertung | `module "habitat" { source = "git::…?ref=${var.blueprint_version}" }`: geht nur in OpenTofu |
| `templatestring`, `setproduct`, `cidrsubnet` | Funk-Kanäle und Adressen für jedes Modul in jedem Sektor |
| `try`, `can`, `convert` | Unvollständige Wrack-Daten verarbeiten |
| `plan -out` und `apply plan.tfplan` | Den Plan erst MIRA zeigen, dann genau diesen anwenden |
| `-target-file`, `-exclude-file` | Eine Liste von Teilen, die während des Schauers nicht angefasst werden |
| `-lint` (Experiment) | Die Übergabenotiz enthält ein ungenutztes `local`. tofu findet es selbst |
| `symbols` (Experiment) | Eine eigene Funktion `shield_for(sector)` in einer Symbol-Bibliothek |
| `deprecated` an `variable`/`output` | Den eigenen Bauplan weiterentwickeln, ohne die Kollegin zu brechen |
| `providers mirror` | Ersatzteile für die nächste Schicht vorhalten |

Bewusst **nicht** im Spiel: `cloud`-Block und `tofu login` (brauchen einen echten Dienst, siehe „Alles kostenlos und lokal“), `remote-exec` und `file`-Provisioner (bräuchten SSH zu einem Ziel; denkbar, wenn Ebene 2 Container hat), Backends wie `s3`, `gcs`, `azurerm` (echte Cloud). Sie bekommen trotzdem eine Handbuchseite, ohne Häkchen, mit einem Satz, warum es sie gibt.

## Kapitelplan

Kapitel 1 und 2 bleiben, wie sie sind, mit zwei kleinen Ergänzungen in Kapitel 2. Danach sieben neue Kapitel, die zusammen die Decks 1 und 2 aus dem Konzept füllen („OpenTofu Grundlagen“, „OpenTofu fortgeschritten“). In der Laufbahn aus `plan.md` wären das die Ränge „Technikerin“ und „Anlagenverantwortung“.

| Kapitel | Titel | Kern | Neue Provider-/API-Teile | Ernstfall am Ende |
| --- | --- | --- | --- | --- |
| 1 | Der erste Schild ✅ | resource, apply, import, commit | – | erste Nacht |
| 2 | Das Labor ✅ (+ `output`, `depends_on`) | Referenzen, count, state | – | schwerer Schauer |
| 3 | Die Sektorkarte | Variablen, Typen, `validation`, `locals`, `for_each`, Funktionen, `console`, erste Data Source | `station_sensor_array`, `data "station_forecast"` | Schauer aus der Richtung, die man vergessen hat |
| 4 | Ohne Lücke | `lifecycle` komplett, `-replace`, `-target`, `terraform_data`, `dynamic`, Provisioner als Warnung | `station_airlock`, Schild-Segmente | Schildtausch mitten im angekündigten Schauer |
| 5 | Der Bauplan | Module, `moved`, `state mv`, Git-Quelle, `graph` | Bauplan-Archiv | zweites Habitat, neue Crew zieht ein |
| 6 | Das Wrackfeld | Data Sources, `import`-Block mit `for_each`, `-generate-config-out`, `removed`, `refresh-only`, `check` | `data "station_debris"`, `data "station_module(s)"` | das Wrackfeld treibt vorbei, Zeitfenster |
| 7 | Schichtwechsel | Remote State, Locks, Workspaces, `terraform_remote_state`, `tofu test` | Stationsarchiv (`http`-Backend), Simulator | Kollegin und man selbst bauen gleichzeitig |
| 8 | Ersatzteile | Versionen, Lockfile, Breaking Change, Aliase, Provider-Funktionen | Provider 0.2, Fähre als zweiter Endpunkt | Upgrade, während die Fähre andockt |
| 9 | Codes | `sensitive`, Verschlüsselung, Ephemeral, Write-only | `ephemeral "station_dock_code"`, `access_code_wo` | Datendieb, Rotation |

Jedes Kapitel folgt dem bestehenden Muster: Aufgaben mit gestuften Hinweisen (Frage, Werkzeug, Erklärung), Hinweise zur Lage aus den echten Fehlermeldungen, ein Ernstfall, Rückblick am Ende. Nach jedem Kapitel ist das Gelernte im freien Spiel nützlich, nicht nur abgehakt: Variablen machen die Nacht einstellbar, Module machen Ausbau billig, Tests verhindern teure Fehler.

Ab Kapitel 4 tauchen die Forschungsaufträge auf. Kapitel 3 bis 9 ergeben zusammen mit den Aufträgen **jede** Seite des Feldhandbuchs außer denen, die bewusst nicht im Spiel sind.

## Erfolge

Die elf bestehenden bleiben. Neu, je eine Gruppe im Feldhandbuch und ein paar besondere Momente. Namen sind Vorschläge.

### Für vollständige Gruppen

| Erfolg | Bedingung |
| --- | --- |
| **Stellschrauben** | Alle Seiten „Eingaben und Ausdrücke“ |
| **Ohne Lücke** | Alle Seiten „Lebenszyklus“ |
| **Architektin** | Alle Seiten „Baupläne und Umbau“ |
| **Bestandsaufnahme** | Alle Seiten „Bestand und Wirklichkeit“ |
| **Schichtbetrieb** | Alle Seiten „Zusammenarbeit“ |
| **Ersatzteillager** | Alle Seiten „Provider und Versionen“ |
| **Verschwiegen** | Alle Seiten „Geheimnisse“ |
| **Forscherin** | Fünf Forschungsaufträge |
| **Das ganze Handbuch** | Jede Seite, die ein Häkchen haben kann |

### Besondere Momente

| Erfolg | Bedingung | Versteckt |
| --- | --- | --- |
| **Umzug ohne Abriss** | Ein `moved` mit `plan` ohne `destroy` | |
| **Die Reihenfolge stimmt** | `depends_on` hat einen Budgetfehler verhindert | |
| **Lückenlos** | Schild per `create_before_destroy` getauscht, während ein Schauer lief | |
| **Nicht diese Tür** | `prevent_destroy` hat ein `apply` gestoppt | |
| **Erst lesen, dann schreiben** | `plan -refresh-only` vor dem nächsten `apply` | |
| **Schrottsammlerin** | Fünf Wrackteile mit einem `import`-Block | |
| **Loslassen** | `removed` mit `destroy = false`, das Modul lebt weiter | |
| **Grüner Test** | Erstes `tofu test` ohne Fehler | |
| **Rot war gewollt** | Ein Test mit `expect_failures`, der besteht | |
| **Wer hat den Lock?** | Fremden Lock erst angesehen, dann `force-unlock` | |
| **Sim zuerst** | Ein Umbau lief erst im Workspace `sim`, dann in `default` | |
| **Festgezurrt** | Lockfile committet, bevor die neue Provider-Version kam | |
| **RTFM** (aus dem Konzept) | `providers schema -json` oder `metadata functions` benutzt und danach eine Funktion verwendet | |
| **Spurlos** | Andock-Code nur ephemeral, nie im State | |
| **Rotiert** | Nach dem Datendieb Schlüssel gewechselt, alter als `fallback` | |
| **Tippfehler-Detektiv** | `tofu console` vor einem `apply` benutzt | ja |
| **Handarbeit** | `tofu state mv` statt `moved` (es geht, aber MIRA zieht die Augenbraue hoch) | ja |
| **Schlüssellochchirurgin** | `-target` während eines Schauers | ja |
| **Alter Hase** | `tofu taint` benutzt (veraltet) | ja, Anti |
| **Provisorischer Provisioner** | Ein `local-exec` gebaut | ja, Anti |
| **Kein Terraform** | Etwas, das nur OpenTofu kann: `.tofu`-Datei, frühe Auswertung oder Verschlüsselung | ja |
| **Ins Experiment** | `-lint` oder `symbols` benutzt | ja |
| **Klartext** | Ein Secret committet (Anti, mit Datendieb) | ja, Anti |

## Reihenfolge der Arbeit

Der Plan ist groß. Vorschlag für kleine, einzeln spielbare Schritte, jeweils mit Tests wie bisher (Go-Tests, `provider/test-e2e.sh`, `shell/test_story.py`, Durchlauf in Godot):

1. **Codeleser und Feldhandbuch:** Shell meldet die Konfiguration, Welt-API leitet Code-Fakten ab, Handbuch im Logbuch mit den Seiten für Kapitel 1 und 2. Danach sind die bestehenden Kapitel schon „abgehakt“, und man sieht, was alles fehlt. Das ist der wichtigste Schritt, weil er auch die Lust auf den Rest weckt.
2. **Kapitel 2 ergänzen:** `output` und `depends_on`.
3. **Kapitel 3** mit `station_sensor_array` und der ersten Data Source.
4. **Kapitel 4** mit `station_airlock` und Schild-Segmenten.
5. **Kapitel 5 und 6:** Module und Bestand. Ab hier die Forschungsaufträge.
6. **Kapitel 7:** Stationsarchiv und Simulator in der Welt-API (der größte technische Brocken).
7. **Kapitel 8 und 9.**

## Offene Fragen

- **Ein Dokument oder viele Kapitel?** Neun Kapitel nur für OpenTofu sind viel, bevor Kubernetes kommt. Alternative: Kapitel 3 bis 9 kürzer halten (drei bis fünf Aufgaben) und mehr in die Forschungsaufträge legen.
- **Wie viel Zwang?** Soll die Geschichte jede Seite verlangen, oder reicht es, wenn das Feldhandbuch sie anbietet? Vorschlag: Die Geschichte verlangt die Kernfunktionen, der Rest ist freiwillig, aber immer mit einem echten Nutzen im freien Spiel.
- **Darf der Codeleser alle Dateien lesen?** Er braucht nur `.tf` und Verwandte im Arbeitsordner. Was im Repo sonst liegt, bleibt unberührt.
- **Verschlüsselter State und MIRAs Abgleich:** Nach Kapitel 9 braucht der Abgleich die Passphrase. Kommt sie als Umgebungsvariable in den Container, oder wird MIRAs Zugang selbst eine Lektion (eigene Passphrase, `fallback`)?
- **Kapitel 7 und der echte Mehrspieler:** Die zweite Schicht ist eine NPC-Kollegin, die per Skript echte `tofu`-Befehle gegen das Stationsarchiv ausführt. Kein Mehrspieler, aber echte Locks.
