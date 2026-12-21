package story

import (
	"strings"

	"github.com/NickSchmahl/drift/world-api/internal/coderead"
)

// The field handbook: one page for each part of OpenTofu the station can use. A page unlocks once
// the player used it for real: a successful tofu command, or code that a successful plan, apply or
// test ran with. Pages are sorted by topic; the story is not.

// tofuCall is one tofu command line: the subcommand and every argument after "tofu".
type tofuCall struct {
	sub  string
	args []string
}

// flag says whether a flag is set, as -name, -name=value or --name.
func (c tofuCall) flag(name string) bool {
	for _, a := range c.args {
		a = strings.TrimPrefix(a, "-")
		a = strings.TrimPrefix(a, "-")
		if a == name || strings.HasPrefix(a, name+"=") {
			return true
		}
	}
	return false
}

// second is the first argument after the subcommand that is not a flag, e.g. "mv" in `tofu state mv`.
func (c tofuCall) second() string {
	seen := false
	for _, a := range c.args {
		if strings.HasPrefix(a, "-") {
			continue
		}
		if seen {
			return a
		}
		seen = a == c.sub
	}
	return ""
}

func (c tofuCall) is(sub string, second ...string) bool {
	if c.sub != sub {
		return false
	}
	if len(second) == 0 {
		return true
	}
	s := c.second()
	for _, want := range second {
		if s == want {
			return true
		}
	}
	return false
}

// page is one entry in the handbook.
type page struct {
	id, group, title string
	// question is shown while the page is locked, text once it is unlocked.
	question, text string
	// code lists code facts (see coderead) that unlock the page; a trailing * matches a prefix.
	code []string
	// call unlocks the page with a successful tofu command.
	call func(tofuCall) bool
}

type handbookGroup struct{ id, title, achievement, achievementTitle string }

var handbookGroups = []handbookGroup{
	{"basics", "Grundlagen", "group_basics", "Grundausbildung"},
	{"inputs", "Eingaben und Ausdrücke", "group_inputs", "Stellschrauben"},
	{"lifecycle", "Lebenszyklus", "group_lifecycle", "Ohne Lücke"},
	{"blueprints", "Baupläne und Umbau", "group_blueprints", "Architektin"},
	{"inventory", "Bestand und Wirklichkeit", "group_inventory", "Bestandsaufnahme"},
	{"teamwork", "Zusammenarbeit", "group_teamwork", "Schichtbetrieb"},
	{"providers", "Provider und Versionen", "group_providers", "Ersatzteillager"},
	{"secrets", "Geheimnisse", "group_secrets", "Verschwiegen"},
	{"workshop", "Werkstatt", "group_workshop", "Tüftlerin"},
}

func sub(name string, second ...string) func(tofuCall) bool {
	return func(c tofuCall) bool { return c.is(name, second...) }
}

func withFlag(name string, subs ...string) func(tofuCall) bool {
	return func(c tofuCall) bool {
		for _, s := range subs {
			if c.sub == s && c.flag(name) {
				return true
			}
		}
		return false
	}
}

var handbookPages = []page{
	// --- basics ---
	{id: "resource", group: "basics", title: "resource",
		question: "Wie wird aus Code ein Ding auf der Station?",
		text:     "Ein `resource`-Block beschreibt, was es geben soll. `tofu apply` baut, ändert oder reißt ab, bis die Wirklichkeit zum Code passt.",
		code:     []string{"block:resource"}},
	{id: "init", group: "basics", title: "tofu init",
		question: "Woher weiß tofu, wie man mit der Station spricht?",
		text:     "`tofu init` lädt die Provider aus `required_providers` und richtet den Ordner ein. Nach jeder Änderung an Providern, Modulen oder Backend wieder.",
		call:     sub("init")},
	{id: "plan", group: "basics", title: "tofu plan",
		question: "Wie sieht man, was passieren würde, ohne dass es passiert?",
		text:     "`tofu plan` vergleicht Code, State und Wirklichkeit und zeigt jede Änderung mit + (bauen), ~ (ändern), - (abreißen) und -/+ (ersetzen). Es ändert nichts.",
		call:     sub("plan")},
	{id: "apply", group: "basics", title: "tofu apply",
		question: "Wie wird der Plan wahr?",
		text:     "`tofu apply` plant noch einmal, fragt nach und führt dann aus. Was gebaut ist, steht danach im State.",
		call:     sub("apply")},
	{id: "destroy", group: "basics", title: "tofu destroy",
		question: "Wie baut man alles wieder ab, was der Code gebaut hat?",
		text:     "`tofu destroy` (oder `tofu apply -destroy`) reißt alles ab, was im State steht. Auf einer Raumstation selten eine gute Idee, aber gut zu wissen.",
		call: func(c tofuCall) bool {
			return c.sub == "destroy" || (c.sub == "apply" && c.flag("destroy"))
		}},
	{id: "import_cmd", group: "basics", title: "tofu import",
		question: "Wie kommt etwas, das schon da ist, in den Code, ohne es neu zu bauen?",
		text:     "`tofu import ADRESSE ID` trägt ein bestehendes Objekt in den State ein. Den passenden Block schreibst du selbst; `tofu plan` zeigt, ob er stimmt.",
		call:     sub("import")},
	{id: "reference", group: "basics", title: "Referenzen",
		question: "Wie zeigt Code auf anderen Code?",
		text:     "`station_module.habitat.id` ist eine Referenz. tofu leitet daraus die Reihenfolge ab: Was referenziert wird, kommt zuerst.",
		code:     []string{"ref:resource"}},
	{id: "count", group: "basics", title: "count",
		question: "Wie baut man vier gleiche Dinge ohne Kopieren?",
		text:     "`count = 4` macht aus einem Block vier Instanzen, `count.index` unterscheidet sie. Fällt eine aus der Mitte weg, rutschen die anderen nach.",
		code:     []string{"meta:count", "ref:count.index"}},
	{id: "state_list", group: "basics", title: "tofu state list",
		question: "Was verwaltet tofu eigentlich?",
		text:     "`tofu state list` zeigt jede Adresse im State. Was dort fehlt, gehört nicht deinem Code.",
		call:     sub("state", "list")},
	{id: "output", group: "basics", title: "output",
		question: "Wie gibt der Code eine Zahl heraus, statt dass du sie suchst?",
		text:     "Ein `output` zeigt nach `apply` einen Wert an. `tofu output` liest ihn später wieder, auch für Skripte.",
		code:     []string{"block:output"}},
	{id: "depends_on", group: "basics", title: "depends_on",
		question: "Was, wenn tofu eine Abhängigkeit nicht sehen kann?",
		text:     "`depends_on = [...]` erzwingt eine Reihenfolge, die keine Referenz verrät. Sparsam benutzen: Eine echte Referenz ist meistens besser.",
		code:     []string{"meta:depends_on", "module:depends_on", "output:depends_on"}},
	{id: "fmt", group: "basics", title: "tofu fmt",
		question: "Wer rückt den Code ordentlich ein?",
		text:     "`tofu fmt` formatiert alle Dateien im Ordner nach einer festen Regel. `-check` prüft nur, ohne zu ändern.",
		call:     sub("fmt")},
	{id: "validate", group: "basics", title: "tofu validate",
		question: "Ist der Code überhaupt gültig, bevor man die Station fragt?",
		text:     "`tofu validate` prüft Syntax, Typen und Referenzen ohne Welt-API und ohne State.",
		call:     sub("validate")},

	// --- inputs ---
	{id: "variable", group: "inputs", title: "variable",
		question: "Wie ändert man einen Wert, ohne den Code anzufassen?",
		text:     "Ein `variable`-Block ist eine Eingabe. Im Code heißt sie `var.name`; den Wert bekommt sie aus `default`, `-var`, einer `.tfvars`-Datei oder der Umgebung (`TF_VAR_name`).",
		code:     []string{"block:variable", "ref:var"}},
	{id: "tfvars", group: "inputs", title: ".tfvars",
		question: "Wie hält man Werte für Tag und Nacht getrennt?",
		text:     "In `.tfvars`-Dateien stehen nur Werte. `*.auto.tfvars` lädt tofu von selbst, andere mit `-var-file=nacht.tfvars`.",
		code:     []string{"file:tfvars"},
		call: func(c tofuCall) bool {
			return (c.sub == "plan" || c.sub == "apply") && (c.flag("var-file") || c.flag("var"))
		}},
	{id: "type", group: "inputs", title: "Typen",
		question: "Wie verhindert man, dass jemand eine Zahl einträgt, wo eine Liste hingehört?",
		text:     "`type = map(number)` oder `object({ strength = number, port = optional(string) })` legt fest, was eine Variable annimmt. Falsches lehnt tofu ab, bevor es plant.",
		code:     []string{"variable:type"}},
	{id: "validation", group: "inputs", title: "validation",
		question: "Wie bekommt eine Eingabe eigene Regeln mit eigener Fehlermeldung?",
		text:     "Ein `validation`-Block in einer Variable prüft `condition` und meldet sonst `error_message`. Das greift, bevor der Provider gefragt wird.",
		code:     []string{"variable:validation"}},
	{id: "locals", group: "inputs", title: "locals",
		question: "Wie rechnet man etwas einmal aus und benutzt es an drei Stellen?",
		text:     "`locals { budget = ... }` gibt einem Ausdruck einen Namen: `local.budget`.",
		code:     []string{"block:locals", "ref:local"}},
	{id: "for_each", group: "inputs", title: "for_each",
		question: "Wie baut man mehrere Dinge, die einen Namen statt einer Nummer haben?",
		text:     "`for_each` nimmt eine Map oder ein Set. Jede Instanz heißt nach ihrem Schlüssel (`each.key`). Fällt einer weg, bleiben die anderen unberührt, anders als bei `count`.",
		code:     []string{"meta:for_each", "ref:each"}},
	{id: "for_expr", group: "inputs", title: "for-Ausdruck",
		question: "Wie macht man aus einer Liste eine andere?",
		text:     "`[for s in var.sectors : s.strength]` baut eine Liste, `{for k, v in ... : k => v}` eine Map, `if` filtert.",
		code:     []string{"expr:for"}},
	{id: "splat", group: "inputs", title: "Splat [*]",
		question: "Wie bekommt man ein Attribut von allen Instanzen auf einmal?",
		text:     "`station_solar_array.lab[*].health` ist die Kurzform von `[for p in station_solar_array.lab : p.health]`.",
		code:     []string{"expr:splat"}},
	{id: "conditional", group: "inputs", title: "Bedingung",
		question: "Wie hat ein Wert nachts einen anderen Wert als tagsüber?",
		text:     "`var.night ? 90 : 40`. Beide Seiten müssen denselben Typ haben.",
		code:     []string{"expr:conditional"}},
	{id: "functions", group: "inputs", title: "Funktionen",
		question: "Rechnen, zusammenfügen, nachschlagen: Was kann tofu von Haus aus?",
		text:     "Rund 120 eingebaute Funktionen, etwa `sum`, `max`, `lookup`, `merge`, `format`, `toset`. Ausprobieren geht in `tofu console`.",
		code:     []string{"function:*"}},
	{id: "templatefile", group: "inputs", title: "templatefile",
		question: "Wie wird aus einer Vorlage ein Text mit Werten aus dem Code?",
		text:     "`templatefile(\"bericht.tftpl\", { ... })` liest eine Vorlage mit `${...}`, `%{ for }` und `%{ if }`. `templatestring` macht dasselbe mit einem String.",
		code:     []string{"function:templatefile", "function:templatestring"}},
	{id: "console", group: "inputs", title: "tofu console",
		question: "Wo probiert man einen Ausdruck aus, bevor er in den Code kommt?",
		text:     "`tofu console` wertet Ausdrücke mit deinem Code und State aus. Beenden mit `exit` oder Strg+D.",
		call:     sub("console")},
	{id: "data", group: "inputs", title: "data",
		question: "Wie liest man etwas, das man nicht selbst verwaltet?",
		text:     "Ein `data`-Block fragt den Provider nach etwas, das schon existiert, und baut nichts. Seine Werte kann der übrige Code benutzen.",
		code:     []string{"data:provider", "ref:data"}},

	// --- lifecycle ---
	{id: "create_before_destroy", group: "lifecycle", title: "create_before_destroy",
		question: "Wie tauscht man etwas aus, ohne dass eine Lücke entsteht?",
		text:     "Normal reißt tofu beim Ersetzen erst ab und baut dann neu. Mit `create_before_destroy = true` steht der Neue, bevor der Alte geht.",
		code:     []string{"lifecycle:create_before_destroy"}},
	{id: "prevent_destroy", group: "lifecycle", title: "prevent_destroy",
		question: "Wie schützt man etwas davor, aus Versehen abgerissen zu werden?",
		text:     "Mit `prevent_destroy = true` bricht jeder Plan ab, der das Objekt zerstören würde. Erst den Schutz aus dem Code nehmen, dann geht es.",
		code:     []string{"lifecycle:prevent_destroy"}},
	{id: "ignore_changes", group: "lifecycle", title: "ignore_changes",
		question: "Was, wenn jemand ein Attribut von Hand ändern darf?",
		text:     "`ignore_changes = [strength]` lässt tofu Abweichungen bei diesem Attribut übersehen. Gebaut wird trotzdem mit dem Wert aus dem Code.",
		code:     []string{"lifecycle:ignore_changes"}},
	{id: "replace_triggered_by", group: "lifecycle", title: "replace_triggered_by",
		question: "Wie wird etwas neu gebaut, wenn sich etwas anderes ändert?",
		text:     "`replace_triggered_by = [station_module.dock]` ersetzt das Objekt, sobald das Genannte ersetzt oder geändert wird.",
		code:     []string{"lifecycle:replace_triggered_by"}},
	{id: "precondition", group: "lifecycle", title: "precondition",
		question: "Wie hält man eine Annahme fest, die vor dem Bau stimmen muss?",
		text:     "Ein `precondition`-Block in `lifecycle` (oder an einem `output`) prüft eine Bedingung beim Planen und bricht mit deiner Meldung ab.",
		code:     []string{"lifecycle:precondition", "output:precondition"}},
	{id: "postcondition", group: "lifecycle", title: "postcondition",
		question: "Wie prüft man, ob das Gebaute wirklich so ist, wie es sein soll?",
		text:     "`postcondition` prüft nach dem Bau oder Lesen, mit `self` für das Objekt selbst.",
		code:     []string{"lifecycle:postcondition"}},
	{id: "enabled", group: "lifecycle", title: "enabled",
		question: "Wie baut man etwas nur, wenn eine Bedingung stimmt, ohne [0] überall?",
		text:     "`lifecycle { enabled = var.x }` (neu in OpenTofu 1.11). Ausgeschaltet ist die Ressource `null`. Den Umzug von `count = x ? 1 : 0` übernimmt tofu selbst.",
		code:     []string{"lifecycle:enabled"}},
	{id: "replace", group: "lifecycle", title: "-replace",
		question: "Wie baut man ein einzelnes Teil gezielt neu, obwohl der Code gleich bleibt?",
		text:     "`tofu apply -replace=station_solar_array.lab[2]` ersetzt genau dieses Objekt.",
		call:     withFlag("replace", "plan", "apply")},
	{id: "target", group: "lifecycle", title: "-target",
		question: "Wie wendet man im Notfall nur einen Teil an?",
		text:     "`-target=ADRESSE` beschränkt den Plan auf ein Objekt und seine Abhängigkeiten. Für Notfälle, nicht für jeden Tag: Danach weicht der Rest vom Code ab.",
		code:     nil,
		call: func(c tofuCall) bool {
			return (c.sub == "plan" || c.sub == "apply") && (c.flag("target") || c.flag("target-file"))
		}},
	{id: "exclude", group: "lifecycle", title: "-exclude",
		question: "Und umgekehrt: alles außer einem Teil?",
		text:     "`-exclude=ADRESSE` (OpenTofu) lässt ein Objekt aus. `-exclude-file` liest eine Liste.",
		call: func(c tofuCall) bool {
			return (c.sub == "plan" || c.sub == "apply") && (c.flag("exclude") || c.flag("exclude-file"))
		}},
	{id: "terraform_data", group: "lifecycle", title: "terraform_data",
		question: "Gibt es eine Ressource, die nichts baut?",
		text:     "`terraform_data` ist eingebaut und braucht keinen Provider. Sie hält einen Wert im State und eignet sich als Auslöser für `replace_triggered_by`.",
		code:     []string{"resource:terraform_data"}},
	{id: "dynamic", group: "lifecycle", title: "dynamic",
		question: "Wie erzeugt man verschachtelte Blöcke aus einer Liste?",
		text:     "`dynamic \"segment\" { for_each = ...; content { ... } }` schreibt für jedes Element einen Block.",
		code:     []string{"dynamic"}},
	{id: "provisioner", group: "lifecycle", title: "Provisioner",
		question: "Kann tofu nach dem Bau ein Skript laufen lassen?",
		text:     "`provisioner \"local-exec\"` läuft nur beim Erstellen, nie wieder, und tofu weiß nicht, was es getan hat. Die Doku nennt es den letzten Ausweg.",
		code:     []string{"provisioner:*"}},

	// --- blueprints ---
	{id: "module_local", group: "blueprints", title: "module",
		question: "Wie schreibt man einen Bauplan einmal und benutzt ihn dreimal?",
		text:     "Ein Ordner mit `.tf`-Dateien ist ein Modul. `module \"x\" { source = \"./modules/habitat\" }` benutzt ihn, Variablen sind seine Eingaben.",
		code:     []string{"module:local", "module:git", "module:remote"}},
	{id: "module_outputs", group: "blueprints", title: "Modul-Outputs",
		question: "Wie kommt ein Wert aus einem Bauplan heraus?",
		text:     "Was ein Modul als `output` anbietet, heißt außen `module.x.name`. Mehr sieht man von innen nicht.",
		code:     []string{"ref:module"}},
	{id: "module_for_each", group: "blueprints", title: "for_each an module",
		question: "Drei Habitate aus einem Bauplan?",
		text:     "`for_each` und `count` gehen auch an `module`-Blöcken. Jede Instanz ist ein eigener Satz Ressourcen.",
		code:     []string{"module:for_each", "module:count"}},
	{id: "moved", group: "blueprints", title: "moved",
		question: "Wie zieht man etwas im Code um, ohne es abzureißen?",
		text:     "`moved { from = ...; to = ... }` sagt tofu, dass eine Adresse jetzt anders heißt. Der Plan zeigt „has moved to“ statt Abriss und Neubau, und der Block bleibt als Notiz im Code.",
		code:     []string{"block:moved"}},
	{id: "state_mv", group: "blueprints", title: "tofu state mv",
		question: "Geht der Umzug auch von Hand?",
		text:     "`tofu state mv ALT NEU` ändert nur den State. Es geht, steht aber in keinem Code: Wer den Code anderswo anwendet, reißt ab. Darum mag MIRA `moved` lieber.",
		call:     sub("state", "mv")},
	{id: "module_git", group: "blueprints", title: "Module aus Git",
		question: "Wie holt man einen Bauplan aus einem Archiv, in einer festen Version?",
		text:     "`source = \"git::file:///srv/bauplaene.git//habitat?ref=v1.0\"`. `?ref=` nagelt einen Tag oder Commit fest.",
		code:     []string{"module:git_ref"}},
	{id: "get", group: "blueprints", title: "tofu get",
		question: "Wie lädt man Baupläne neu, ohne alles neu einzurichten?",
		text:     "`tofu get` (mit `-update` auch neuere) lädt nur Module. `tofu init` kann das auch.",
		call:     sub("get")},
	{id: "graph", group: "blueprints", title: "tofu graph",
		question: "Wer hängt an wem?",
		text:     "`tofu graph` gibt den Abhängigkeitsgraphen im DOT-Format aus. Graphviz macht ein Bild daraus.",
		call:     sub("graph")},
	{id: "module_providers", group: "blueprints", title: "providers an module",
		question: "Wie baut ein Bauplan an einem anderen Ort?",
		text:     "`providers = { station = station.ferry }` gibt einem Modul eine andere Provider-Konfiguration mit.",
		code:     []string{"module:providers"}},

	// --- inventory ---
	{id: "import_block", group: "inventory", title: "import-Block",
		question: "Wie übernimmt man Bestand als Code, den man prüfen und committen kann?",
		text:     "`import { to = ...; id = ... }` erledigt den Import beim nächsten `apply`, mit Plan vorher. Anders als der Befehl steht er im Code.",
		code:     []string{"block:import"}},
	{id: "import_for_each", group: "inventory", title: "import mit for_each",
		question: "Fünf Teile auf einmal übernehmen?",
		text:     "`import`-Blöcke nehmen `for_each` (OpenTofu): einer für die ganze Liste.",
		code:     []string{"import:for_each"}},
	{id: "generate_config", group: "inventory", title: "-generate-config-out",
		question: "Kann tofu die Blöcke für Importiertes selbst schreiben?",
		text:     "`tofu plan -generate-config-out=neu.tf` schreibt für `import`-Blöcke ohne passenden `resource`-Block einen Entwurf. Bei tofu noch experimentell; immer nachlesen.",
		call:     withFlag("generate-config-out", "plan")},
	{id: "removed", group: "inventory", title: "removed",
		question: "Wie gibt man etwas ab, ohne es zu zerstören?",
		text:     "`removed { from = ...; lifecycle { destroy = false } }` nimmt es aus dem State. Das Objekt lebt weiter, gehört aber nicht mehr deinem Code.",
		code:     []string{"block:removed"}},
	{id: "state_rm", group: "inventory", title: "tofu state rm",
		question: "Geht das Loslassen auch von Hand?",
		text:     "`tofu state rm ADRESSE` vergisst ein Objekt, ohne es abzureißen. Wie `state mv`: wirkt sofort, steht aber in keinem Code.",
		call:     sub("state", "rm")},
	{id: "refresh_only", group: "inventory", title: "-refresh-only",
		question: "Was hat sich in der Wirklichkeit geändert, ohne dass du etwas geändert hast?",
		text:     "`tofu plan -refresh-only` zeigt nur die Abweichungen der Welt vom State. `apply -refresh-only` übernimmt sie in den State, ohne etwas zu bauen.",
		call:     withFlag("refresh-only", "plan", "apply")},
	{id: "check", group: "inventory", title: "check",
		question: "Wie prüft man bei jedem Plan eine Regel, ohne den Plan abzubrechen?",
		text:     "Ein `check`-Block mit `assert` warnt, wenn die Bedingung nicht stimmt. Er hält nichts auf, er sagt nur Bescheid.",
		code:     []string{"check:assert"}},
	{id: "check_data", group: "inventory", title: "check mit data",
		question: "Kann eine Prüfung selbst nachsehen?",
		text:     "Ein `data`-Block innerhalb von `check` wird nur für diese Prüfung gelesen. Schlägt er fehl, gibt es eine Warnung, keinen Abbruch.",
		code:     []string{"check:data"}},
	{id: "state_show", group: "inventory", title: "tofu state show",
		question: "Was genau weiß tofu über ein einzelnes Objekt?",
		text:     "`tofu state show ADRESSE` zeigt alle Attribute aus dem State.",
		call:     sub("state", "show")},
	{id: "show", group: "inventory", title: "tofu show",
		question: "Wie sieht man den ganzen State oder einen gespeicherten Plan?",
		text:     "`tofu show` zeigt den State lesbar, `tofu show plan.tfplan` einen gespeicherten Plan, `-json` beides für Maschinen.",
		call:     sub("show")},

	// --- teamwork ---
	{id: "backend", group: "teamwork", title: "backend",
		question: "Wo liegt der State, wenn zwei Menschen am selben Code arbeiten?",
		text:     "Ein `backend`-Block im `terraform`-Block legt den State woanders ab, etwa per `http` im Stationsarchiv. Ohne Backend liegt er als `terraform.tfstate` im Ordner.",
		code:     []string{"backend:*"}},
	{id: "migrate_state", group: "teamwork", title: "init -migrate-state",
		question: "Wie zieht ein bestehender State in ein neues Backend um?",
		text:     "`tofu init -migrate-state` kopiert ihn hinüber, nachdem es gefragt hat.",
		call:     withFlag("migrate-state", "init")},
	{id: "force_unlock", group: "teamwork", title: "tofu force-unlock",
		question: "Was tun, wenn ein Lock hängen bleibt?",
		text:     "`tofu force-unlock LOCK_ID` löst einen fremden Lock. Erst nachsehen, wer ihn hält und ob dort noch etwas läuft.",
		call:     sub("force-unlock")},
	{id: "workspace", group: "teamwork", title: "Workspaces",
		question: "Wie probiert man denselben Code gefahrlos aus?",
		text:     "`tofu workspace new sim` legt einen zweiten State für denselben Code an. Im Code heißt der aktuelle `terraform.workspace`.",
		code:     []string{"ref:terraform.workspace"},
		call:     sub("workspace", "new", "select")},
	{id: "remote_state", group: "teamwork", title: "terraform_remote_state",
		question: "Wie liest man die Outputs eines anderen Projekts?",
		text:     "`data \"terraform_remote_state\"` liest den State eines anderen Codes und gibt seine Outputs als `outputs` heraus.",
		code:     []string{"data:terraform_remote_state"}},
	{id: "test", group: "teamwork", title: "tofu test",
		question: "Wie testet man einen Bauplan, bevor er gebaut wird?",
		text:     "`*.tftest.hcl`-Dateien enthalten `run`-Blöcke mit `assert`. `tofu test` führt sie aus und räumt danach auf.",
		code:     []string{"test:run"},
		call:     sub("test")},
	{id: "mock_provider", group: "teamwork", title: "mock_provider",
		question: "Kann man testen, ohne die echte Station anzufassen?",
		text:     "`mock_provider \"station\" {}` ersetzt den Provider im Test. `mock_resource` und `mock_data` legen fest, was er zurückgibt.",
		code:     []string{"test:mock_provider", "test:mock_resource", "test:mock_data"}},
	{id: "test_override", group: "teamwork", title: "override im Test",
		question: "Wie tut man im Test so, als hätte ein Objekt andere Werte?",
		text:     "`override_resource`, `override_data` und `override_module` setzen Werte für einzelne Adressen.",
		code:     []string{"test:override_resource", "test:override_data", "test:override_module"}},
	{id: "expect_failures", group: "teamwork", title: "expect_failures",
		question: "Wie testet man, dass eine Regel wirklich greift?",
		text:     "`expect_failures = [var.sectors]` lässt einen `run` bestehen, wenn genau diese Prüfung fehlschlägt.",
		code:     []string{"test:expect_failures"}},
	{id: "machine", group: "teamwork", title: "-json",
		question: "Wie liest ein Skript, was tofu weiß?",
		text:     "`tofu output -json`, `tofu show -json` und `tofu plan -json` geben maschinenlesbare Ausgabe. MIRAs Abgleich ist ein Skript wie jedes andere.",
		call: func(c tofuCall) bool {
			return (c.sub == "output" || c.sub == "show" || c.sub == "plan" || c.sub == "apply") && c.flag("json")
		}},
	{id: "state_pull", group: "teamwork", title: "tofu state pull",
		question: "Wie sieht der State im Archiv aus?",
		text:     "`tofu state pull` gibt den State aus dem Backend als JSON aus, `state push` schreibt ihn zurück (Vorsicht).",
		call:     sub("state", "pull", "push")},

	// --- providers ---
	{id: "provider_version", group: "providers", title: "Provider-Versionen",
		question: "Welche Version des Providers darf es sein?",
		text:     "`version = \"~> 0.1\"` in `required_providers` erlaubt 0.1.x, aber nicht 0.2. Welche genau benutzt wird, steht im Lockfile.",
		code:     []string{"terraform:provider_version"}},
	{id: "lockfile", group: "providers", title: ".terraform.lock.hcl",
		question: "Warum hat die Kollegin eine andere Provider-Version?",
		text:     "`tofu init` schreibt die gewählte Version mit Prüfsummen in `.terraform.lock.hcl`. Die Datei gehört ins Repo, dann bekommen alle dieselbe.",
		code:     []string{"file:lock"}},
	{id: "init_upgrade", group: "providers", title: "init -upgrade",
		question: "Wie kommt man an eine neuere Version, die die Bedingung erlaubt?",
		text:     "`tofu init -upgrade` wählt neu und schreibt den Lockfile um. Vorher den Changelog lesen.",
		call:     withFlag("upgrade", "init")},
	{id: "required_version", group: "providers", title: "required_version",
		question: "Wie sagt Code, mit welcher OpenTofu-Version er läuft?",
		text:     "`required_version = \">= 1.12\"` im `terraform`-Block, oder `language { compatible_with { opentofu = \">= 1.12\" } }` (neu in 1.12).",
		code:     []string{"terraform:required_version", "language:compatible_with"}},
	{id: "alias", group: "providers", title: "Provider-Alias",
		question: "Wie spricht derselbe Code mit zwei Stationen?",
		text:     "Ein zweiter `provider`-Block mit `alias = \"ferry\"`, und an der Ressource `provider = station.ferry`.",
		code:     []string{"provider:alias"}},
	{id: "provider_for_each", group: "providers", title: "for_each an provider",
		question: "Zwei Fähren, ein Block?",
		text:     "Seit OpenTofu 1.9 geht `for_each` an Provider-Blöcken mit `alias`; die Ressource wählt mit `provider = station.ferry[each.key]`.",
		code:     []string{"provider:for_each"}},
	{id: "provider_function", group: "providers", title: "Provider-Funktionen",
		question: "Kann ein Provider eigene Funktionen mitbringen?",
		text:     "`provider::station::name(...)` ruft eine Funktion des Providers. Welche es gibt, zeigt `tofu metadata functions -json` oder `providers schema -json`.",
		code:     []string{"function:provider"}},
	{id: "schema", group: "providers", title: "Was kann der Provider?",
		question: "Wo steht, welche Ressourcen und Attribute es gibt?",
		text:     "`tofu providers schema -json` gibt das ganze Schema aus, mit allen Beschreibungen. `tofu metadata functions -json` listet die Funktionen.",
		call: func(c tofuCall) bool {
			return c.is("providers", "schema") || c.is("metadata", "functions")
		}},
	{id: "replace_provider", group: "providers", title: "state replace-provider",
		question: "Was, wenn im State ein Provider mit altem Namen steht?",
		text:     "`tofu state replace-provider ALT NEU` schreibt die Herkunft der Einträge um.",
		call:     sub("state", "replace-provider")},
	{id: "providers_lock", group: "providers", title: "providers lock und mirror",
		question: "Wie hält man Ersatzteile für andere Rechner vor?",
		text:     "`tofu providers lock` trägt Prüfsummen für weitere Plattformen ein, `tofu providers mirror DIR` legt Provider als lokales Lager ab.",
		call:     sub("providers", "lock", "mirror")},

	// --- secrets ---
	{id: "sensitive", group: "secrets", title: "sensitive",
		question: "Wie verschwindet ein Code aus der Ausgabe von plan?",
		text:     "`sensitive = true` an `variable` oder `output` (oder `sensitive(...)`) blendet den Wert aus. Im State steht er trotzdem.",
		code:     []string{"variable:sensitive", "output:sensitive", "function:sensitive"}},
	{id: "nonsensitive", group: "secrets", title: "nonsensitive",
		question: "Und wenn ein Wert gar nicht geheim ist?",
		text:     "`nonsensitive(...)` hebt die Markierung auf, `issensitive(...)` fragt sie ab. Nur benutzen, wenn wirklich nichts Geheimes drin ist.",
		code:     []string{"function:nonsensitive", "function:issensitive"}},
	{id: "encryption", group: "secrets", title: "State-Verschlüsselung",
		question: "Wie schützt man den State selbst?",
		text:     "Ein `encryption`-Block im `terraform`-Block (OpenTofu) verschlüsselt State und Plan, etwa mit `key_provider \"pbkdf2\"` und `method \"aes_gcm\"`.",
		code:     []string{"terraform:encryption"}},
	{id: "fallback", group: "secrets", title: "Schlüsselwechsel",
		question: "Wie wechselt man den Schlüssel, ohne den alten State zu verlieren?",
		text:     "Ein `fallback` nennt die alte Methode. tofu liest mit der alten und schreibt mit der neuen.",
		code:     []string{"encryption:fallback"}},
	{id: "ephemeral_resource", group: "secrets", title: "ephemeral",
		question: "Gibt es Werte, die nie im State landen?",
		text:     "Ein `ephemeral`-Block (OpenTofu 1.11) öffnet etwas nur für die Dauer eines Laufs, etwa einen Andock-Code. Er steht weder im State noch im Plan.",
		code:     []string{"block:ephemeral"}},
	{id: "ephemeral_value", group: "secrets", title: "ephemeral an variable und output",
		question: "Wie reicht man einen Wert durch, ohne ihn zu speichern?",
		text:     "`ephemeral = true` an `variable` oder `output`. Solche Werte dürfen nur dorthin, wo auch nichts gespeichert wird.",
		code:     []string{"variable:ephemeral", "output:ephemeral"}},
	{id: "write_only", group: "secrets", title: "Write-only-Attribute",
		question: "Wie schickt man einen Code an die Station, ohne dass tofu ihn behält?",
		text:     "Attribute mit `_wo` am Ende nimmt der Provider an, aber sie landen nie im State. Für Änderungen gibt es meist ein Versionsattribut daneben.",
		code:     []string{"attribute:write_only"}},

	// --- workshop ---
	{id: "json_syntax", group: "workshop", title: "JSON-Syntax",
		question: "Was, wenn ein Programm den Code schreiben soll?",
		text:     "`.tf.json`-Dateien sind derselbe Code als JSON. Für Menschen umständlich, für Skripte ideal.",
		code:     []string{"file:json"}},
	{id: "override_file", group: "workshop", title: "Override-Dateien",
		question: "Wie ändert man etwas, ohne die Hauptdatei anzufassen?",
		text:     "Dateien namens `override.tf` oder `*_override.tf` überschreiben einzelne Attribute anderer Blöcke. Selten nötig, schwer zu lesen.",
		code:     []string{"file:override"}},
	{id: "tofu_file", group: "workshop", title: ".tofu-Dateien",
		question: "Kann man Code schreiben, den nur OpenTofu sieht?",
		text:     "Eine `.tofu`-Datei hat Vorrang vor einer gleichnamigen `.tf`-Datei. Terraform ignoriert sie.",
		code:     []string{"file:tofu"}},
	{id: "early_eval", group: "workshop", title: "Frühe Auswertung",
		question: "Darf eine Variable in `module.source` stehen?",
		text:     "In OpenTofu ja (seit 1.8): Variablen und locals werden in `source`, `version` und `backend` früh ausgewertet.",
		code:     []string{"module:early_eval"}},
	{id: "collections", group: "workshop", title: "Mengen und Adressen",
		question: "Jedes Modul in jedem Sektor, jedes mit eigener Adresse?",
		text:     "`setproduct` bildet alle Kombinationen, `cidrsubnet` teilt Adressbereiche, `flatten` macht Listen flach.",
		code:     []string{"function:setproduct", "function:cidrsubnet", "function:cidrsubnets", "function:flatten"}},
	{id: "try_can", group: "workshop", title: "try und can",
		question: "Wie geht man mit unvollständigen Daten um?",
		text:     "`try(a, b)` nimmt den ersten Ausdruck ohne Fehler, `can(x)` sagt, ob einer gelingt. `convert(...)` (neu in 1.13) wandelt Typen.",
		code:     []string{"function:try", "function:can", "function:convert"}},
	{id: "plan_out", group: "workshop", title: "plan -out",
		question: "Wie wendet man genau den Plan an, den jemand geprüft hat?",
		text:     "`tofu plan -out=plan.tfplan` speichert ihn, `tofu apply plan.tfplan` führt genau ihn aus, ohne neu zu planen.",
		call:     withFlag("out", "plan")},
	{id: "lint", group: "workshop", title: "-lint",
		question: "Findet tofu auch Unordnung, die kein Fehler ist?",
		text:     "`-lint=all` an `validate`, `plan` oder `apply` (Experiment in 1.13) meldet etwa ungenutzte `locals` als Warnung.",
		call:     withFlag("lint", "validate", "plan", "apply", "refresh")},
	{id: "symbols", group: "workshop", title: "Symbol-Bibliotheken",
		question: "Kann man eigene Funktionen schreiben?",
		text:     "`*.sym.hcl`-Dateien mit `function`, `typedef` und `values`, eingebunden über `symbols` (Experiment in 1.13, kann sich noch ändern).",
		code:     []string{"block:symbols", "file:symbols"}},
	{id: "deprecated", group: "workshop", title: "deprecated",
		question: "Wie kündigt ein Bauplan an, dass eine Eingabe bald wegfällt?",
		text:     "`deprecated = \"Nimm stattdessen ...\"` an `variable` oder `output` warnt alle, die sie noch benutzen.",
		code:     []string{"variable:deprecated", "output:deprecated"}},
	{id: "taint", group: "workshop", title: "taint",
		question: "Wie hat man früher ein Teil als kaputt markiert?",
		text:     "`tofu taint` markiert ein Objekt zum Ersetzen beim nächsten `apply`, `untaint` nimmt es zurück. Veraltet: `-replace` zeigt dasselbe im Plan, bevor es passiert.",
		call:     func(c tofuCall) bool { return c.sub == "taint" || c.sub == "untaint" }},
	{id: "template_directives", group: "workshop", title: "Template-Direktiven",
		question: "Schleifen mitten in einem String?",
		text:     "`\"%{ for k, v in m }${k}=${v} %{ endfor }\"`, dazu `%{ if }` und `~` gegen Leerzeichen.",
		code:     []string{"expr:template_for"}},
}

// outsidePage is in the handbook without a checkmark: it needs something Drift does not have.
type outsidePage struct{ title, text string }

var outsidePages = []outsidePage{
	{"cloud und tofu login", "Der `cloud`-Block und `tofu login` brauchen einen Dienst im Netz (TACOS). Drift bleibt lokal."},
	{"Backends s3, gcs, azurerm …", "Sie legen den State bei einem echten Cloud-Anbieter ab. Auf der Station gibt es nur das Stationsarchiv (`http`)."},
	{"remote-exec und file", "Diese Provisioner brauchen SSH zu einem Zielrechner. Vielleicht später, wenn auf der Station Container laufen."},
}

func pageByID(id string) *page {
	for i := range handbookPages {
		if handbookPages[i].id == id {
			return &handbookPages[i]
		}
	}
	return nil
}

func (p *page) matchesFact(fact string) bool {
	for _, c := range p.code {
		if c == fact || (strings.HasSuffix(c, "*") && strings.HasPrefix(fact, strings.TrimSuffix(c, "*"))) {
			if c == "function:*" && strings.HasPrefix(fact, "function:provider") {
				continue
			}
			return true
		}
	}
	return false
}

// --- what the client and the shell see ---

// HandbookPage is one page as the client shows it.
type HandbookPage struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	Question string            `json:"question"`
	Text     string            `json:"text,omitempty"`
	Unlocked bool              `json:"unlocked"`
	Example  *coderead.Example `json:"example,omitempty"`
}

// HandbookGroup is a topic with its pages.
type HandbookGroup struct {
	ID       string         `json:"id"`
	Title    string         `json:"title"`
	Unlocked int            `json:"unlocked"`
	Pages    []HandbookPage `json:"pages"`
}

// Handbook is the whole field handbook.
type Handbook struct {
	Unlocked int             `json:"unlocked"`
	Total    int             `json:"total"`
	Groups   []HandbookGroup `json:"groups"`
	Outside  []HandbookPage  `json:"outside"`
}

// HandbookSummary is part of the story state, so the client can announce new pages.
type HandbookSummary struct {
	Unlocked int    `json:"unlocked"`
	Total    int    `json:"total"`
	Latest   string `json:"latest,omitempty"`
}

// Handbook returns all pages.
func (e *Engine) Handbook() Handbook {
	var h Handbook
	e.call(func() { h = e.handbook() })
	return h
}

func (e *Engine) handbook() Handbook {
	h := Handbook{Total: len(handbookPages)}
	for _, g := range handbookGroups {
		hg := HandbookGroup{ID: g.id, Title: g.title}
		for i := range handbookPages {
			p := &handbookPages[i]
			if p.group != g.id {
				continue
			}
			hp := HandbookPage{ID: p.id, Title: p.title, Question: p.question}
			if ex, ok := e.p.Pages[p.id]; ok {
				ex := ex
				hp.Unlocked, hp.Text, hp.Example = true, p.text, &ex
				hg.Unlocked++
				h.Unlocked++
			}
			hg.Pages = append(hg.Pages, hp)
		}
		h.Groups = append(h.Groups, hg)
	}
	for _, o := range outsidePages {
		h.Outside = append(h.Outside, HandbookPage{ID: "", Title: o.title, Question: o.text})
	}
	return h
}

func (e *Engine) handbookSummary() HandbookSummary {
	s := HandbookSummary{Unlocked: len(e.p.Pages), Total: len(handbookPages)}
	if p := pageByID(e.p.LastPage); p != nil {
		s.Latest = p.title
	}
	return s
}

// --- unlocking ---

func (e *Engine) unlockPage(id string, ex coderead.Example) {
	if _, ok := e.p.Pages[id]; ok || pageByID(id) == nil {
		return
	}
	e.p.Pages[id] = ex
	e.p.LastPage = id
	e.groupAchievements()
}

func (e *Engine) groupAchievements() {
	for _, g := range handbookGroups {
		complete := true
		for i := range handbookPages {
			if handbookPages[i].group == g.id {
				if _, ok := e.p.Pages[handbookPages[i].id]; !ok {
					complete = false
					break
				}
			}
		}
		if complete {
			e.unlock(g.achievement)
		}
	}
	if len(e.p.Pages) == len(handbookPages) {
		e.unlock("handbook_complete")
	}
}

// handbookFromCall unlocks the pages a successful tofu command earns.
func (e *Engine) handbookFromCall(c tofuCall, line string) {
	for i := range handbookPages {
		p := &handbookPages[i]
		if p.call != nil && p.call(c) {
			e.unlockPage(p.id, coderead.Example{Code: "$ " + line})
		}
	}
}

// handbookFromCode unlocks the pages for code that tofu just ran with successfully.
func (e *Engine) handbookFromCode(facts coderead.Facts, withTests bool) {
	for _, f := range facts.Names() {
		if coderead.IsTest(f) && !withTests {
			continue
		}
		for i := range handbookPages {
			p := &handbookPages[i]
			if p.matchesFact(f) {
				e.unlockPage(p.id, facts[f])
			}
		}
	}
}

// Counter names for what happened while a tofu command ran, see tofuCalls.
const (
	countCmdDeleted   = "cmd_deleted"
	countCmdAdopted   = "cmd_adopted"
	countRefreshFirst = "refresh_pending"
	countConsoleFirst = "console_pending"
	scrapCollectorMin = 5
)

// tofuCalls looks at each tofu command in a reported line: handbook pages and the achievements
// that depend on how a command was used. Code counts only when tofu succeeded with it.
func (e *Engine) tofuCalls(c Command) {
	var facts coderead.Facts
	read := func() coderead.Facts {
		if facts == nil {
			facts = coderead.Read(c.Config)
		}
		return facts
	}
	for _, seg := range segmentSplit.Split(c.Line, -1) {
		args := strings.Fields(seg)
		if len(args) == 0 || args[0] != "tofu" || c.Exit != 0 {
			continue
		}
		call := tofuCall{sub: subcommand(args[1:]), args: args[1:]}
		e.handbookFromCall(call, strings.Join(args, " "))
		switch call.sub {
		case "plan", "apply", "test":
			e.handbookFromCode(read(), call.sub == "test")
		}
		if call.sub == "apply" && !call.flag("destroy") && !call.flag("refresh-only") {
			e.p.Applied = map[string]bool{}
			for f := range read() {
				e.p.Applied[f] = true
			}
		}
		e.achievementsFromCall(call, read())
	}
	// What the world logged during this line belongs to it and to nothing after.
	if strings.Contains(c.Line, "tofu") {
		e.p.Counts[countCmdDeleted], e.p.Counts[countCmdAdopted] = 0, 0
	}
}

func (e *Engine) achievementsFromCall(c tofuCall, facts coderead.Facts) {
	has := func(names ...string) bool {
		for _, n := range names {
			if _, ok := facts[n]; ok {
				return true
			}
		}
		return false
	}
	switch c.sub {
	case "test":
		e.unlock("tests_green")
		if has("test:expect_failures") {
			e.unlock("expected_red")
		}
	case "providers", "metadata":
		if c.is("providers", "schema") || c.is("metadata", "functions") {
			e.unlock("rtfm")
		}
	case "state":
		if c.is("state", "mv") {
			e.unlock("by_hand")
		}
	case "taint":
		e.unlock("old_hand")
	case "console":
		e.p.Counts[countConsoleFirst] = 1
	}
	if c.flag("lint") {
		e.unlock("experiment")
	}
	if c.sub != "plan" && c.sub != "apply" {
		return
	}
	if c.flag("target") && e.world.Sim().ShowerActive {
		e.unlock("keyhole")
	}
	if has("file:tofu", "module:early_eval", "terraform:encryption") {
		e.unlock("not_terraform")
	}
	if has("block:symbols", "file:symbols") {
		e.unlock("experiment")
	}
	if c.flag("refresh-only") {
		e.p.Counts[countRefreshFirst] = 1
		return
	}
	if c.sub != "apply" || c.flag("destroy") {
		return
	}
	if e.p.Counts[countRefreshFirst] > 0 {
		e.unlock("read_first")
		e.p.Counts[countRefreshFirst] = 0
	}
	if e.p.Counts[countConsoleFirst] > 0 {
		e.unlock("typo_detective")
		e.p.Counts[countConsoleFirst] = 0
	}
	deleted := e.p.Counts[countCmdDeleted]
	if has("block:moved") && deleted == 0 {
		e.unlock("moved_no_demolition")
	}
	if has("removed:keep") && deleted == 0 {
		e.unlock("let_go")
	}
	if has("block:import") && e.p.Counts[countCmdAdopted] >= scrapCollectorMin {
		e.unlock("scrap_collector")
	}
	if has("provisioner:local-exec") {
		e.unlock("provisioner")
	}
}
