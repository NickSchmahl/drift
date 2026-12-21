# Drift – Alles aus OpenTofu

Stand: 21.12.2026. Vorschlag, noch nicht festgelegt. Lebendes Dokument.

Zweite Fassung: Die erste hatte ein Kapitel je Funktionsgruppe. Das las sich wie ein Lehrbuch. Jetzt erzählt jedes Kapitel eine Geschichte, und die Funktionen kommen gemischt darin vor, so wie man sie in der Wirklichkeit braucht.

## Ziel

Nicks Wunsch: Im Spiel soll man **jede Art von Block und jedes wichtige Werkzeug von OpenTofu** mindestens einmal sinnvoll benutzen. Für jedes gibt es einen Anlass auf der Station, bei dem es wirklich hilft, und einen Erfolg dafür. Dazu gehören auch Dinge, die man im Alltag selten sieht oder gar nicht kennt.

Der Grundsatz bleibt: Das Spiel lügt nie über die Werkzeuge. Jede Lektion läuft mit echtem `tofu` gegen den echten Provider `drift/station` und die echte Welt-API. Was ein Block tut, zeigt das Werkzeug, nicht das Spiel.

## Echt, nicht nachgebaut

Nichts in diesem Plan baut OpenTofu nach. Die Trennung ist dieselbe wie bei einer echten Cloud:

| Teil | Wer liefert es | Wie echt |
| --- | --- | --- |
| `tofu` selbst, jede Blockart, jeder Befehl, jede Fehlermeldung | OpenTofu 1.13, unverändert im Container | Kein Wrapper, kein Alias, keine abgefangene Ausgabe. `prevent_destroy` stoppt ein `apply`, weil tofu es stoppt, nicht das Spiel |
| Provider `drift/station` | wir, wie jeder Anbieter seinen Provider schreibt | Echtes Plugin-Protokoll (Terraform Plugin Framework), echter State, echtes `import`. Die Ressourcen sind ausgedacht, aber sie verhalten sich wie die von AWS oder Hetzner |
| Welt-API | wir, als „Cloud“ hinter dem Provider | Wie die API eines Anbieters. Das Stationsarchiv ist ein HTTP-Server für tofus eingebautes `http`-Backend, wie ihn Firmen selbst betreiben |
| Bauplan-Archiv | ein echtes Git-Repo | Module kommen über tofus Git-Quelle mit `?ref=` |
| Tests | `tofu test` mit `mock_provider` | Die Testlogik ist tofus eigene |
| Codeleser (siehe unten) | wir | **Beobachtet nur**, für Handbuch und Erfolge. Er entscheidet nie, ob Code gültig ist oder was er bewirkt. Das sagt tofu, und gezählt wird erst, wenn tofu erfolgreich war |

Wo das Spiel Wirkung beurteilt, liest es sie an tofus eigenen Ausgaben (`tofu show -json`; MIRAs Abgleich kann `plan -json` nutzen, dort stehen `previous_address` bei `moved` und `importing` bei Importen) oder an den Aufrufen, die beim Provider ankommen (ein `moved` ohne Löschen und Neubau, die Welt-ID bleibt).

Die eine Grauzone: Um zu sehen, *welche* Blöcke im Code stehen, zerlegt der Codeleser die Dateien selbst, mit HashiCorps `hcl`-Bibliothek, die auch tofu benutzt. Er liest dabei nur Struktur (gibt es einen `moved`-Block?), keine Bedeutung.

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
| `station_berth` (Koje, `occupant` erzwingt Neubau), `station_sensor_array`, `station_airlock`, `station_power_bus`, `station_antenna`, `station_drone_bay` | Ressourcen (schon im Konzept) | mehr Abhängigkeiten, `for_each`, `lifecycle` |
| Schild mit verschachtelten `segment`-Blöcken (Richtung, Stärke) | Block in einer Ressource | `dynamic` |
| Schildtyp `model` (`mk1`, `mk2`), Wechsel erzwingt Neubau | Attribut | `create_before_destroy` |
| `data "station_module"`, `data "station_modules"` | Data Sources | Bestehendes lesen statt abtippen |
| `data "station_forecast"` (Meteoritenvorhersage der Sensoren) | Data Source | Code reagiert auf die Welt, `check` mit `data` |
| `data "station_debris"` (Wrackteile im Umkreis) | Data Source | `import` mit `for_each`, `-generate-config-out` |
| `ephemeral "station_dock_code"` (Andock-Code für ein Schiff, gilt nur kurz) | Ephemeral Resource | Geheimnisse ohne State |
| `access_code_wo` an der Luftschleuse | Write-only-Attribut | Geheimnisse ohne State |
| `provider::station::power_for(model, strength)` (gibt es), `provider::station::opposite(port)` | Provider-Funktionen | Funktionen aus dem Provider |
| Version `0.2.0` mit Breaking Change (z. B. `capacity` heißt jetzt `output_kw`) | neue Provider-Version im Mirror | Version-Constraints, Lockfile, `init -upgrade` |
| zweiter Endpunkt: die Versorgungsfähre mit eigener Welt-API-Adresse | Provider-Konfiguration | `alias`, `provider = station.ferry`, `for_each` über Provider |
| `data "station_manifest"` (Ladeliste und Passagiere der Fähre) | Data Source | Daten von außen als Eingabe für `for_each` |

### Was die Welt-API dafür lernen muss

- **Stationsarchiv:** ein `http`-Backend mit Locking (`address`, `lock_address`, `unlock_address`). Damit werden Remote State, Locks und `force-unlock` echt, ohne fremden Dienst. Die zweite Schicht (eine NPC-Kollegin) kann einen Lock halten und einschlafen.
- **Simulator:** eine zweite, abgeschottete Welt je Workspace. Der Provider schickt `terraform.workspace` nicht von selbst mit, also bekommt er ein Attribut `world` (z. B. `world = terraform.workspace`). Im Workspace `sim` treffen Meteoriten nichts Echtes.
- **Bauplan-Archiv:** ein Git-Repo im Shell-Container (`/srv/bauplaene.git`) mit getaggten Modulen. Quelle dann `git::file:///srv/bauplaene.git//habitat?ref=v1.0`. Eine echte Modul-Registry braucht HTTPS mit Hostnamen und eigener CA; das ist möglich, aber erst später.
- **Codeleser** (siehe oben) und **Feldhandbuch** als neue Tabellen neben den Erfolgen.


## Geschichten statt Lehrbuch

### Grundsätze

- **Die Lage kommt zuerst, die Funktion danach.** Kein Kapitel heißt nach einer Funktion, keine Aufgabe sagt „schreib einen `moved`-Block“. Die Aufgabe sagt, was auf der Station passieren soll („Zieh das Habitat in den Bauplan um. Es schlafen Leute darin.“). Welche Funktion hilft, findet man selbst, über MIRAs gestufte Hinweise (Frage, Werkzeug, Erklärung) oder über die Doku.
- **Gemischt wie im echten Betrieb.** Jedes Kapitel bringt fünf bis acht neue Dinge aus verschiedenen Ecken: ein Block, ein Befehl, eine `lifecycle`-Option, eine Funktion. Das Feldhandbuch sortiert sie hinterher nach Themen, die Geschichte nicht.
- **Alles kommt wieder.** Was in einem Kapitel neu ist, braucht man später unter Druck noch einmal, oft in neuer Form: `for_each` zuerst an Kojen, dann an `import`-Blöcken, dann an Modulen.
- **Mehrere Wege zählen.** Die Story prüft das Ergebnis in der Welt, nicht den Weg. Ein Habitat lässt sich mit `moved` oder mit `tofu state mv` umziehen, beides löst die Aufgabe. Das Feldhandbuch und die Erfolge zeigen dann, dass es noch einen anderen Weg gab, und MIRA sagt, warum sie den einen lieber mag.
- **Fehler sind Teil der Geschichte.** Viele Lektionen entstehen erst, wenn der naheliegende Weg schiefgeht, und tofu sagt es selbst: `count` nummeriert Kojen um und will welche abreißen, in denen schon jemand schläft, ein `apply` ohne `create_before_destroy` lässt eine Lücke im Schild.
- **Figuren tragen die Gründe.** Die Basis schickt Aufträge, die Fähre bringt Menschen, Juno arbeitet nachts am selben Code, eine Inspektorin prüft am Ende. Dafür braucht man Remote State, Locks und Tests, nicht weil das Handbuch sie verlangt.

### Kapitel 1 und 2 (gibt es)

Bleiben, wie sie sind. In Kapitel 2 kommen zwei kleine Aufgaben dazu, beide aus einer Lage heraus (umgesetzt):

- MIRA fragt nach der freien Energie fürs Labor. Statt im Logbuch zu rechnen, gibt der Code sie aus: `output`.
- Nach dem schweren Schauer scheitert der Wiederaufbau am Energiebudget, weil tofu den Schild vor dem Panel baut (schon beobachtet, `plan.md` M3). Die Abhängigkeit hinschreiben: `depends_on`.

### Kapitel 3 · Die Fähre (gibt es)

Die Basis schickt die Versorgungsfähre mit Ersatzteilen, einem neuen Schildtyp und vier Leuten: Juno, Oskar, Tamsin und Ilka. Die Drift-7 hat kein Dock, keine Schleuse und keine Kojen.

| Was passiert | Was man dabei benutzt |
| --- | --- |
| Funkkontakt: Die Fähre hat ein eigenes Bordsystem (`http://world-api:8080/ferry`), das nur seine Passagierliste herausgibt. Die Station selbst verweist dorthin | zweiter `provider` mit `alias`, `data "station_manifest"` mit `provider = station.ferry`, `output` |
| Dock und Schleuse anbauen | `station_module` (dock), `station_airlock` |
| MIRA: „Die Schleuse darf nie aus Versehen weg.“ `tofu plan -destroy` weigert sich danach | `lifecycle { prevent_destroy = true }` |
| Kojen für alle auf der Liste, je 2 Energie | `for_each`, `toset`, `each.key`, Werte aus einer Data Source (oder `count`) |
| Die Fähre dockt an, alle ziehen ein. Oskar fliegt mit der Fähre zurück, die Liste wird kürzer. Mit `count` rücken die Kojen auf, tofu will belegte Kojen ersetzen, die Station lehnt ab, das `apply` scheitert halb. MIRA erklärt das Aufrücken | `for_each`, oder von `count` nach `for_each` mit `moved`-Blöcken. Der Schritt endet erst mit einem `apply`, das durchgeht |
| Die Fähre bringt Mk2-Schilde (halber Schaden, `strength × 3/4` Energie, zwei Minuten Anlauf; der Provider wartet darauf). Ein Staubstrom trifft jedes Modul mit Bewohnern, an dem kein Schild hält. Tausch am Habitat | `model` erzwingt Neubau, `lifecycle { create_before_destroy = true }`, beim Tausch laufen beide: `locals`, `provider::station::power_for`, mehr Panels, `depends_on` |

Ohne `create_before_destroy` steht das Habitat beim Tausch mindestens zwei Minuten ohne Schild da, und der Staub trifft es viermal, immer gleich (kein Zufall). Die Fähre bleibt am Ende am Dock. Wenn sie ablegt, fragt der `data`-Block ein Bordsystem, das nicht mehr antwortet: Aufhänger für Kapitel 4.

Erfolge: **Einer bleibt an Bord** (Liste kürzer, keine belegte Koje angefasst) und **Lückenlos** (Tausch ohne Staubtreffer).

### Kapitel 4 · Das Wrackfeld

Die Sensoren melden ein treibendes Trümmerfeld: die Reste des Lagers der alten Crew. Brauchbare Teile, aber nur einen Tag lang in Reichweite, und manche Brocken kommen der Station gefährlich nahe.

| Was passiert | Was man dabei benutzt |
| --- | --- |
| Ohne Sensor sieht man nichts. Sensor bauen, dann die Trümmer auflisten | neue Ressource `station_sensor_array`, `data "station_debris"` |
| MIRA will bei jedem Plan gewarnt werden, wenn ein Brocken auf Kollisionskurs ist | `check` mit eigenem `data "station_forecast"` und `assert` |
| Nur Teile mit genug Zustand bergen. Die Schwelle soll Juno später ändern können, ohne den Code zu lesen | `variable` mit `type` und `validation`, `.tfvars` |
| Fünf Teile auf einmal übernehmen, nicht fünfmal tippen. tofu schreibt die Blöcke selbst. Manche Trümmer haben unvollständige Daten | `import`-Block mit `for_each`, `for`-Ausdruck mit `if`, `plan -generate-config-out` (bei tofu noch experimentell), `try` |
| Ein geborgenes Teil gehört einer anderen Station. Zurückgeben, nicht verschrotten | `removed` mit `lifecycle { destroy = false }` |
| Ein Brocken trifft. Was ist jetzt anders? Erst ansehen, dann entscheiden. Ein Panel hat einen Haarriss | `plan -refresh-only`, `apply -replace` |
| Ernstfall: Das Feld zieht durch. Keine Zeit für den halben Umbau, nur die Schilde | `-target` (und MIRAs Warnung, warum das die Ausnahme bleibt) |

### Kapitel 5 · Die Nachtschicht

Juno, seit der Fähre an Bord, übernimmt die Nachtschicht. Ab jetzt arbeiten zwei Menschen am selben Code, und alles, was allein egal war, wird wichtig. Juno ist eine Figur im Spiel; ihre Befehle sind echte `tofu`- und `git`-Aufrufe, die ein Skript ausführt.

| Was passiert | Was man dabei benutzt |
| --- | --- |
| Juno sieht deinen State nicht, er liegt auf deinem Gerät. Umzug ins Stationsarchiv | `backend "http"`, `init -migrate-state`, `state pull` |
| Morgens: Junos `apply` ist abgebrochen, sie schläft, der Lock hängt. Erst nachsehen, wer ihn hält, dann lösen | Locking, `force-unlock` |
| Juno hat ihren Zweig mit Provider 0.2 committet, ohne Lockfile. Merge-Konflikt in `main.tf`, und `capacity` heißt jetzt anders | `git merge`, `required_providers` mit `version`, `.terraform.lock.hcl`, `init -upgrade`, Changelog lesen |
| Das Upgrade erst gefahrlos ausprobieren | Workspace `sim` (der Simulator), `terraform.workspace` |
| Juno dreht nachts die Schilde von Hand hoch. Das ist in Ordnung, MIRA soll es nicht jeden Morgen zurückdrehen | `ignore_changes` |
| Junos Antennenprojekt hat einen eigenen State. Der eigene Code braucht die Frequenz daraus | `data "terraform_remote_state"`, `output` |
| Ernstfall: Beide wenden gleichzeitig an, während ein Schauer kommt | der Lock schützt, `-lock-timeout` |

### Kapitel 6 · Familien

Die Basis kündigt drei Familien an. Drei Habitate, alle gleich, Gewächshaus nur, wo Kinder sind, und die Basis nimmt nichts ab, was nicht getestet ist.

| Was passiert | Was man dabei benutzt |
| --- | --- |
| Dreimal denselben Code kopieren? MIRA zeigt, wie Juno es auf ihrer alten Station gemacht hat | lokales `module` mit Variablen und Outputs |
| Das erste Habitat in den Bauplan umziehen. Es schlafen Leute darin | `moved` (oder `state mv`, beides zählt, siehe Grundsätze) |
| Drei Habitate aus einer Liste von Familien | `for_each` an `module` |
| Gewächshaus nur bei Kindern | `enabled` (neu in 1.11), oder erst `count = x ? 1 : 0` und dann der Umzug, den tofu selbst übernimmt |
| Schild mit Segmenten je Richtung, aus einer Liste | `dynamic` |
| Kein Schild an einem Modul ohne Panel, und nach dem Bau muss er laufen | `precondition`, `postcondition` |
| Die Abnahme der Basis: Test, bevor gebaut wird, ohne die echte Station | `tofu test` mit `run`, `assert`, `mock_provider`, `expect_failures` |
| Die Basis schickt ihren offiziellen Bauplan, Version 1.0. Eine Woche später kommt 1.1 mit einer umbenannten Variable | Modul aus Git mit `?ref=`, `tofu get`, `deprecated`, `language { compatible_with }` |
| Ernstfall: Die erste Nacht mit Kindern an Bord | alles muss halten |

Das ist das größte Kapitel. Falls es zu lang wird, wandert der offizielle Bauplan in einen Funkauftrag.

### Kapitel 7 · Das fremde Signal

`comms` empfängt etwas, das kein Schiff der Basis ist. Kurz darauf versucht jemand, mit dem echten Schleusencode anzudocken. Der Code stand seit Kapitel 3 im Klartext im Repo.

| Was passiert | Was man dabei benutzt |
| --- | --- |
| Den Code aus der Datei löschen hilft nicht: Er steht in der Git-Geschichte. Neuen Code setzen, alten ungültig machen | rotieren, `sensitive` an `variable` und `output`, `.tfvars` in `.gitignore` |
| Der neue Code steht trotzdem im State | `encryption` mit `pbkdf2` und `aes_gcm`; MIRAs Abgleich bekommt die Passphrase |
| Besser gar nicht speichern | Write-only-Attribut `access_code_wo`, `variable` mit `ephemeral = true` |
| Jedes ankommende Schiff bekommt einen eigenen Code, der zehn Minuten gilt | `ephemeral "station_dock_code"` |
| Junos Zettel mit der Passphrase lag in der Kantine | Schlüsselwechsel mit `fallback` |
| Ernstfall: Das fremde Schiff versucht es nachts noch einmal | das Logbuch zeigt die Abweisung |

### Kapitel 8 · Die Inspektion

Abschluss der beiden Tofu-Decks aus dem Konzept. Eine Inspektorin der Basis kommt mit der Fähre: Hält die Station, wird man befördert (Anschluss an die Laufbahn in `plan.md`). Fast nichts ist neu, fast alles kommt wieder, aber unter ihren Augen.

| Was sie verlangt | Was man dabei benutzt |
| --- | --- |
| Sauberer, gültiger Code | `tofu fmt -check`, `tofu validate`, auf Wunsch `-lint` (Experiment) |
| Alles, was es gibt, steht im Code | `state list` gegen die Welt, letzte Provisorien `import`ieren |
| Regeln, die immer gelten | `check`-Blöcke für die ganze Station |
| Versionen festgezurrt | `required_version`, Lockfile im Repo |
| Ein Bild für ihren Bericht | `tofu graph` |
| Ein Bericht, den die Antenne zur Basis funkt | `templatefile`, Outputs |
| Eine Nacht ohne Eingriff, sie schaut zu | Erfolg **Schlafwandlerin** unter Aufsicht |

### Zwischen den Kapiteln: Funkaufträge

Im freien Spiel kommen über die Antenne kleine Aufträge von der Basis, von Händlern oder anderen Stationen. Jeder ist in sich abgeschlossen, freiwillig und bringt etwas, das man im Alltag selten braucht oder nicht kennt. Sie ersetzen die „Forschungsaufträge“ der ersten Fassung, sitzen aber in der Welt statt an einer Tafel.

| Auftrag | Was man dabei benutzt |
| --- | --- |
| Das alte Logbuch: Eine State-Datei der alten Crew taucht auf, mit einem Provider namens `legacy/station` | `state replace-provider`, `state show` |
| Die Antenne der alten Crew wurde per Skript „eingestellt“, nur beim Bau, nie wieder | `provisioner "local-exec"`, und warum man es lässt |
| Ein Händler schickt eine Liste von Panels, maschinell erzeugt | `.tf.json` |
| Zwei Fähren gleichzeitig | `provider` mit `for_each` |
| Funkkanäle und Adressen für jedes Modul in jedem Sektor | `setproduct`, `cidrsubnet`, `templatestring` |
| Die Basis will den Plan sehen, bevor er angewendet wird, und genau diesen | `plan -out`, `apply plan.tfplan`, `show -json` |
| Ein Wartungsfenster löst einen Neubau aus | `terraform_data`, `replace_triggered_by` |
| Eine Liste von Teilen, die im Schauer nicht angefasst werden | `-exclude`, `-exclude-file` |
| Eine Testeinstellung, ohne die Hauptdatei anzufassen | Override-Datei `*_override.tf` |
| Etwas, das nur OpenTofu kann | `.tofu`-Datei, frühe Auswertung in `module.source` |
| Eine eigene Funktion `shield_for(sector)` | `symbols` (Experiment) |
| Ersatzteile für die nächste Schicht vorhalten | `providers mirror` |
| Ein Panel als „kaputt“ markieren, wie es früher ging | `taint` (veraltet), danach `-replace` |

Dazu kehren im freien Spiel **Crew-Eingriffe** wieder (aus dem Konzept): Jemand ändert etwas von Hand. Dann braucht man je nach Fall `plan -refresh-only`, `ignore_changes` oder `import`.

### Abdeckung

Jede Seite des Feldhandbuchs kommt mindestens einmal vor. Die wichtigsten mehrfach:

| Seite | zuerst | wieder |
| --- | --- | --- |
| `resource`, `plan`, `apply` | 1 | überall |
| `import` | 1 (Befehl) | 2, 4 (Block mit `for_each`), 8 |
| Referenzen | 2 | überall |
| `output` | 2 | 5, 6, 8 |
| `for_each` | 3 (Kojen) | 4 (Import), 6 (Module) |
| `data` | 3 (Ladeliste) | 4 (Trümmer, Vorhersage), 5 (Remote State) |
| `variable`, `validation` | 4 | 6 (Modul-Eingaben, Test), 7 (`sensitive`, `ephemeral`) |
| `lifecycle` | 3 (`prevent_destroy`, `create_before_destroy`) | 5 (`ignore_changes`), 6 (`enabled`, Bedingungen), Funkauftrag (`replace_triggered_by`) |
| `check` | 4 | 8 |
| Provider-Versionen | 5 | 8 |
| `module` | 6 | 8 |

Bewusst **nicht** im Spiel: `cloud`-Block und `tofu login` (brauchen einen echten Dienst, siehe „Alles kostenlos und lokal“), `remote-exec` und `file`-Provisioner (bräuchten SSH zu einem Ziel; denkbar, wenn Ebene 2 Container hat), Backends wie `s3`, `gcs`, `azurerm` (echte Cloud). Sie bekommen trotzdem eine Handbuchseite, ohne Häkchen, mit einem Satz, warum es sie gibt.

## Erfolge

Die elf bestehenden bleiben. Neu, je eine Gruppe im Feldhandbuch und ein paar besondere Momente. Namen sind Vorschläge.

### Für vollständige Gruppen

| Erfolg | Bedingung |
| --- | --- |
| **Grundausbildung** | Alle Seiten „Grundlagen“ |
| **Stellschrauben** | Alle Seiten „Eingaben und Ausdrücke“ |
| **Ohne Lücke** | Alle Seiten „Lebenszyklus“ |
| **Architektin** | Alle Seiten „Baupläne und Umbau“ |
| **Bestandsaufnahme** | Alle Seiten „Bestand und Wirklichkeit“ |
| **Schichtbetrieb** | Alle Seiten „Zusammenarbeit“ |
| **Ersatzteillager** | Alle Seiten „Provider und Versionen“ |
| **Verschwiegen** | Alle Seiten „Geheimnisse“ |
| **Tüftlerin** | Alle Seiten „Werkstatt“ |
| **Funkerin** | Fünf Funkaufträge erledigt |
| **Das ganze Handbuch** | Jede Seite, die ein Häkchen haben kann |

### Besondere Momente

| Erfolg | Bedingung | Versteckt |
| --- | --- | --- |
| **Einer bleibt an Bord** (gibt es) | Die Passagierliste wurde kürzer, und tofu wollte keine belegte Koje abreißen | |
| **Umzug ohne Abriss** | Ein `moved` mit `plan` ohne `destroy` | |
| **Die Reihenfolge stimmt** | `depends_on` hat einen Budgetfehler verhindert | |
| **Lückenlos** (gibt es) | Habitat-Schild im Staubstrom getauscht, ohne einen Staubtreffer | |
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

Kleine, einzeln spielbare Schritte, jeweils mit Tests wie bisher (Go-Tests, `provider/test-e2e.sh`, `shell/test_story.py`, Durchlauf in Godot):

1. **Codeleser und Feldhandbuch** (erledigt): Shell meldet die Konfiguration, Welt-API leitet Code-Fakten ab, Handbuch im Logbuch mit den Seiten für Kapitel 1 und 2. Danach sind die bestehenden Kapitel schon abgehakt, und man sieht, was alles fehlt.
2. **Kapitel 2 ergänzen** (erledigt): `output` und `depends_on`.
3. **Kapitel 3 · Die Fähre** (erledigt): Schleuse, Kojen, Passagierliste als Data Source, die Fähre als zweiter Endpunkt der Welt-API, Provider-Funktion, Schildtyp `mk2`, Staubstrom. In Godot sind Schleuse, Kojen und Fähre noch unsichtbar (nur das Dock-Modul und der anlaufende Schild sind zu sehen).
4. **Kapitel 4 · Das Wrackfeld:** Sensor, Trümmer und Vorhersage als Data Sources. Ab hier die ersten Funkaufträge.
5. **Kapitel 5 · Die Nachtschicht:** Stationsarchiv (`http`-Backend) und Simulator in der Welt-API, Provider 0.2 im Mirror, Juno als Skript. Der größte technische Brocken.
6. **Kapitel 6 bis 8.**

## Offene Fragen

- **Juno:** Wie sichtbar ist sie? Eine Figur, die nachts an ihrer Konsole sitzt, oder nur Commits, Locks und Notizen? Sie wäre die erste Figur außer MIRA.
- **Kapitel 6 ist groß.** Teilen in „Der Bauplan“ und „Die Abnahme“, oder den offiziellen Bauplan in einen Funkauftrag verschieben?
- **Experimente von tofu** (`-generate-config-out`, `-lint`, `symbols`) können sich mit der nächsten tofu-Version ändern. Darum nur in Funkaufträgen verlangen, nie in der Geschichte (Ausnahme: `-generate-config-out` in Kapitel 4, dort gibt es den Weg von Hand als Alternative).
- **Verschlüsselter State und MIRAs Abgleich:** Nach Kapitel 7 braucht der Abgleich die Passphrase. Kommt sie als Umgebungsvariable in den Container, oder wird MIRAs Zugang selbst Teil der Geschichte (eigene Passphrase, `fallback`)?
- **Beförderung nach Kapitel 8:** Passt das zur Laufbahn aus `plan.md` (M6), oder bleibt die Inspektion vorerst ein Kapitelende ohne Rang?
