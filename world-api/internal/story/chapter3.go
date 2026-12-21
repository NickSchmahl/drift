package story

import (
	"fmt"
	"slices"
	"strings"

	"github.com/NickSchmahl/drift/world-api/internal/world"
)

// Chapter three: the supply ferry. A second provider configuration reads its passenger list,
// a dock with an airlock that must never go by accident (prevent_destroy), berths from the list
// (for_each, or count and the lesson why not), and a shield swap to Mk2 through a dust stream
// (create_before_destroy, energy arithmetic with locals and power_for).

var ferryPassengers = []string{"juno", "oskar", "tamsin", "ilka"}

// leaving is the passenger who flies back with the ferry.
const leaving = "oskar"

const (
	countApplies = "tofu_applies_ok"
	// markSettled is the count of successful applies when the berths were first right.
	markSettled = "mark:berths_settled"
)

// berthErrors counts the station's refusals to touch berths, the sign of count shifting.
func (c *ctx) berthErrors() int {
	return c.e.p.Counts["error:berth_occupied"] + c.e.p.Counts["error:occupant_has_berth"]
}

func chapterThree() chapter {
	return chapter{
		title: "Kapitel 3 · Die Fähre",
		steps: []step{
			stepFerryContact(), stepDock(), stepAirlockGuard(), stepBerths(), stepOneLeaves(), stepMk2Swap(),
		},
		complete: func(c *ctx) {
			hits := c.e.world.DustHits()
			c.e.world.SetDust(false)
			if hits == 0 {
				c.mira(
					"Der Staubstrom liegt hinter uns, und das Habitat hat nicht einen Kratzer. Der neue Schild lief, bevor der alte ging.",
				)
				c.e.unlock("gapless")
			} else {
				c.mira(
					fmt.Sprintf("Der Staubstrom liegt hinter uns. %d-mal hat er das Habitat erwischt, während kein Schild hielt.", hits),
					"Beim nächsten Tausch: `create_before_destroy`. Dann baut tofu erst den neuen und reißt den alten erst ab, wenn der neue steht.",
				)
			}
			c.mira(
				"Juno, Tamsin und Ilka schlafen. Die Fähre bleibt noch ein paar Tage am Dock, dann fliegt sie mit Oskar zurück.",
				"Und wenn sie weg ist? Dann fragt dein `data`-Block ein Bordsystem, das nicht mehr antwortet. Darüber reden wir, bevor sie ablegt.",
			)
			c.milestone("Kapitel 3 abgeschlossen: Die Fähre")
			if err := c.e.world.SetHazards(world.HazardsRandom); err != nil {
				c.milestone("Gefahren umschalten fehlgeschlagen: " + err.Error())
			}
		},
		freePlay: "Freies Spiel: Die Fähre liegt am Dock. Kapitel 4 folgt.",
		recap: []string{
			"Ein zweiter `provider`-Block mit `alias` spricht mit einer anderen Gegenstelle. `provider = station.ferry` wählt ihn aus.",
			"Ein `data`-Block liest, statt zu bauen. Was er liefert, kann Code weiterverwenden.",
			"`lifecycle { prevent_destroy = true }`: tofu verweigert jeden Plan, der das Teil zerstören würde.",
			"`for_each` benennt jede Instanz nach ihrem Schlüssel. Fällt einer weg, bleiben die anderen, wo sie sind. Bei `count` rücken alle dahinter auf.",
			"Ändert sich ein Attribut, das nur ein Neubau ändern kann, ersetzt tofu: erst abbauen, dann bauen. `create_before_destroy` dreht die Reihenfolge um.",
			"`locals` und Funktionen wie `provider::station::power_for` rechnen aus, bevor etwas gebaut wird.",
		},
	}
}

// --- what chapter three looks at ---

func (c *ctx) ferry() *world.Ferry { return c.snap.Ferry }

// dock returns the declared dock module attached to the station, or nil.
func (c *ctx) dock() *world.Object {
	for _, o := range c.snap.Objects {
		if o.Kind == world.KindModule && o.ModuleKind == "dock" && o.ParentID != "" && o.Origin == world.OriginDeclared {
			return o
		}
	}
	return nil
}

// berths maps occupants to their declared berths.
func (c *ctx) berths() map[string]*world.Object {
	out := map[string]*world.Object{}
	for _, o := range c.snap.Objects {
		if o.Kind == world.KindBerth && o.Origin == world.OriginDeclared {
			out[o.Occupant] = o
		}
	}
	return out
}

// everyoneHasBerth: every passenger on the list has a declared berth.
func (c *ctx) everyoneHasBerth() bool {
	f := c.ferry()
	if f == nil {
		return false
	}
	b := c.berths()
	for _, name := range f.Passengers {
		if b[name] == nil {
			return false
		}
	}
	return true
}

// habitatShield returns the declared shield of the habitat with the given model that holds, or nil.
func (c *ctx) habitatShield(model string) *world.Object {
	for _, o := range c.attached(world.KindShield, habitat) {
		if o.Model == model && o.Status != world.StatusUnpowered && o.Status != world.StatusStarting {
			return o
		}
	}
	return nil
}

func names(list []string) string {
	t := make([]string, len(list))
	for i, n := range list {
		t[i] = strings.ToUpper(n[:1]) + n[1:]
	}
	if len(t) < 2 {
		return strings.Join(t, "")
	}
	return strings.Join(t[:len(t)-1], ", ") + " und " + t[len(t)-1]
}

// --- steps ---

func stepFerryContact() step {
	return step{
		id:        "ferry_contact",
		objective: "Lies die Passagierliste der Fähre: zweiter provider, data-Block",
		enter: func(c *ctx) {
			if err := c.e.world.SetHazards(world.HazardsStory); err != nil {
				c.milestone("Gefahren umschalten fehlgeschlagen: " + err.Error())
			}
			c.e.world.FerryArrives(ferryPassengers, []string{"shield_mk2", "ersatzteile"})
			c.mira(
				"Funkspruch von der Basis: Die Versorgungsfähre ist unterwegs. Ersatzteile, ein neuer Schildtyp und vier Leute, die hier wohnen sollen.",
				"Wir haben kein Dock, keine Schleuse und keine Kojen. Und ich weiß nicht einmal, wer genau kommt.",
				"Die Fähre hat ein eigenes Bordsystem, erreichbar unter http://world-api:8080/ferry. Es spricht dieselbe Sprache wie die Station, aber bauen lässt es dich dort nichts. Lies ihre Passagierliste.",
			)
		},
		done: func(c *ctx) bool { return c.ferry() != nil && c.ferry().Reads > 0 },
		hints: []string{
			"Derselbe Provider, aber eine andere Adresse. Wie sagt man tofu, dass es zwei Gegenstellen gibt?",
			"Ein zweiter `provider \"station\"`-Block mit `alias = \"ferry\"` und `endpoint = \"http://world-api:8080/ferry\"`. Zum Lesen statt Bauen gibt es `data`-Blöcke.",
			"`data \"station_manifest\" \"ferry\" { provider = station.ferry }`, dazu ein `output` mit `data.station_manifest.ferry.passengers`. Was der Provider sonst kann: `tofu providers schema -json`.",
		},
	}
}

func stepDock() step {
	return step{
		id:        "dock",
		objective: "Bau ein Dock mit Schleuse an die Station",
		enter: func(c *ctx) {
			list := "niemanden"
			if f := c.ferry(); f != nil {
				list = names(f.Passengers)
			}
			c.mira(
				fmt.Sprintf("Da steht es: %s. Vier Leute.", list),
				"Zuerst brauchen sie einen Ort zum Andocken: ein Dock-Modul, und daran eine Schleuse. Die Fähre legt nur an einer Schleuse an.",
			)
		},
		done: func(c *ctx) bool {
			d := c.dock()
			return d != nil && len(c.attached(world.KindAirlock, d.ID)) > 0
		},
		hints: []string{
			"Welche Ressourcen kennt der Provider inzwischen? Es sind mehr als in Kapitel 2.",
			"Ein `station_module` mit `kind = \"dock\"`, angedockt an einem freien `port` des Habitats. Daran `station_airlock` mit `module = station_module.dock.id`.",
			"`tofu providers schema -json | jq '.provider_schemas[].resource_schemas | keys'` listet alle Ressourcen.",
		},
		situational: []situational{
			{when: toolError("port_occupied"), text: "Der Andockpunkt ist schon belegt. Die Diagnose sagt, womit. Nimm einen anderen `port`."},
			{when: toolError("wrong_module_kind"), text: "Eine Schleuse gehört an ein Dock, nicht an Habitat oder Labor. `module` muss auf das Dock zeigen."},
		},
	}
}

func stepAirlockGuard() step {
	return step{
		id:        "airlock_guard",
		objective: "Die Schleuse darf nie aus Versehen weg: prevent_destroy",
		enter: func(c *ctx) {
			c.mira(
				"Die Schleuse steht. Bald hängt eine Fähre daran, mit Leuten darin.",
				"Ein Tippfehler im Dock, ein `tofu destroy` im falschen Ordner, und tofu reißt sie ab, ohne zu zögern. Sag tofu, dass es das bei der Schleuse nie darf.",
			)
		},
		done: func(c *ctx) bool { return c.applied("lifecycle:prevent_destroy") },
		hints: []string{
			"In jeder Ressource gibt es einen Block, der regelt, wie sie lebt und stirbt. Wie heißt er?",
			"`lifecycle { prevent_destroy = true }` in der Schleuse, dann `tofu apply`. Jeder Plan, der sie zerstören würde, endet danach mit einem Fehler.",
			"Ausprobieren ohne Risiko: `tofu plan -destroy` zeigt dann, dass tofu sich weigert.",
		},
	}
}

func stepBerths() step {
	return step{
		id:        "berths",
		objective: "Kojen im Habitat für alle auf der Passagierliste",
		enter: func(c *ctx) {
			c.mira(
				"Jetzt die Kojen, im Habitat, eine für jeden auf der Liste. Jede braucht 2 Energie für die Lebenserhaltung.",
				"Schreib die Namen nicht ab. Die Liste kommt aus dem Bordsystem der Fähre; nimm sie von dort.",
			)
		},
		done: func(c *ctx) bool { return c.everyoneHasBerth() },
		hints: []string{
			"Wie baust du aus einer Liste mehrere Ressourcen, eine je Name?",
			"`count = length(data.station_manifest.ferry.passengers)` geht. `for_each = toset(data.station_manifest.ferry.passengers)` auch, dann heißt jede Koje nach ihrem Namen: `occupant = each.key`.",
			"Überleg, was passiert, wenn morgen jemand von der Liste fällt. Bei `count` rücken alle dahinter eine Nummer auf.",
		},
		situational: []situational{
			{when: toolError("energy_budget_exceeded"), text: "Vier Kojen, je 2 Energie. Reicht der Rest nicht, braucht es ein Panel mehr."},
			{when: toolError("unknown_occupant"), text: "Der Name steht nicht auf der Liste. Nimm die Namen aus `data.station_manifest.ferry.passengers`, dann gibt es keine Tippfehler."},
			{when: toolError("wrong_module_kind"), text: "Kojen gehören ins Habitat. `module` muss auf das Habitat zeigen."},
		},
	}
}

func stepOneLeaves() step {
	return step{
		id:        "one_leaves",
		objective: "Oskar fliegt zurück: Bau seine Koje ab, und nur seine",
		enter: func(c *ctx) {
			if err := c.e.world.FerryDock(); err != nil {
				c.milestone("Andocken fehlgeschlagen: " + err.Error())
			}
			c.e.p.Mark = c.berthErrors()
			delete(c.e.p.Counts, markSettled)
			c.mira(
				"Die Fähre hat angedockt. Willkommen an Bord, ihr vier.",
			)
			if err := c.e.world.FerryBoard(leaving); err != nil {
				c.milestone("Oskar bleibt: " + err.Error())
			}
			c.mira(
				"Und schon die erste Änderung: Oskar war nur zur Begleitung der Fracht da. Er fliegt mit der Fähre zurück und hat seine Sachen schon wieder an Bord.",
				"Die Passagierliste ist jetzt kürzer. Seine Koje kann weg. Aber nur seine: In den anderen schlafen Leute.",
			)
		},
		// Done after an apply that went through once the berths are right: a failed one can leave
		// the world right but code and state in a tangle (count shifted, half replaced). The report
		// of an apply arrives after its changes, so only applies reported later count.
		done: func(c *ctx) bool {
			b := c.berths()
			if b[leaving] != nil || !c.everyoneHasBerth() {
				return false
			}
			mark, ok := c.e.p.Counts[markSettled]
			if !ok {
				c.e.p.Counts[markSettled] = c.e.p.Counts[countApplies]
				return false
			}
			if c.e.p.Counts[countApplies] <= mark || c.e.p.LastFailed {
				return false
			}
			if c.berthErrors() == c.e.p.Mark {
				c.e.unlock("one_aboard")
			}
			return true
		},
		hints: []string{
			"Erst `tofu plan`. Was will tofu abreißen, was neu bauen, und warum?",
			"Mit `for_each` heißt jede Koje nach ihrem Namen; Oskars fällt weg, die anderen bleiben. Von `count` kommst du dorthin, ohne abzureißen: ein `moved`-Block je Koje, etwa von `station_berth.crew[0]` nach `station_berth.crew[\"juno\"]`.",
			"Richtig ist der Plan, wenn er genau eine Koje abbauen will: Oskars.",
		},
		situational: []situational{
			{when: toolError("berth_occupied"), text: "tofu wollte eine belegte Koje abreißen, die Station hat abgelehnt. Schau in den Plan: Rücken die Nummern auf? Das passiert mit `count`, wenn mitten aus der Liste einer fehlt."},
			{when: toolError("occupant_has_berth"), text: "tofu wollte eine Koje für jemanden bauen, der schon eine hat. Die Kojen sind mit `count` eine Nummer aufgerückt. Mit `for_each` und `moved`-Blöcken bleibt jede Koje bei ihrem Namen."},
		},
	}
}

func stepMk2Swap() step {
	return step{
		id:        "mk2_swap",
		objective: "Tausch den Habitat-Schild gegen Mk2, ohne Lücke",
		enter: func(c *ctx) {
			c.mira(
				"Die Fähre hat ausgeladen. Dabei: ein Schild Mk2. Halber Schaden, aber er zieht drei Viertel seiner Stärke als Energie und braucht zwei Minuten, bis er hält.",
				"Und die Sensoren sehen einen Staubstrom vor uns. Kein Schauer, nur Staub, aber ununterbrochen. Wo Leute schlafen und kein Schild hält, prasselt es.",
				"Tausch den Schild am Habitat gegen einen Mk2. Ohne dass das Habitat dabei ohne Schild dasteht.",
			)
			c.e.world.SetDust(true)
		},
		// Done once the Mk2 holds and the old shield is gone, as after tofu's replacement.
		done: func(c *ctx) bool {
			return c.habitatShield(world.ModelMk2) != nil && len(c.attached(world.KindShield, habitat)) == 1
		},
		hints: []string{
			"Setz `model = \"mk2\"` und frag `tofu plan`. Was steht vor dem Schild, `~` oder `-/+`?",
			"`-/+` heißt: erst abbauen, dann bauen. Dazwischen, und während der Mk2 anläuft, hat das Habitat keinen Schild. `lifecycle { create_before_destroy = true }` macht daraus `+/-`.",
			"Dann laufen beide kurz gleichzeitig und brauchen zusammen Strom. `tofu console`, dann `provider::station::power_for(\"mk2\", 80)`, sagt dir, wie viel der neue zieht. In `locals` kannst du die Rechnung aufschreiben.",
		},
		situational: []situational{
			{when: dustHit, text: "Der Staub trifft das Habitat: Der alte Schild war weg, bevor der neue hielt. Ein `model`-Wechsel heißt Neubau, und tofu baut ohne Anweisung erst ab, dann neu. `create_before_destroy` dreht das um."},
			{when: toolError("energy_budget_exceeded"), text: "Beim Tausch ziehen alter und neuer Schild gleichzeitig. `provider::station::power_for(\"mk2\", 80)` plus der alte, das muss frei sein. Ein Panel mehr, oder erst rechnen und dann entscheiden."},
			{when: toolError("requires_replacement"), text: "`model` lässt sich nicht im laufenden Betrieb ändern, der Schild muss neu gebaut werden. Der Provider plant das von selbst als Ersatz; kommt diese Meldung, lief etwas an tofu vorbei."},
		},
	}
}

func dustHit(c *ctx) bool { return c.e.world.DustHits() > 0 }

// occupied lists who sleeps in a declared berth, sorted.
func (c *ctx) occupied() []string {
	var out []string
	for name, b := range c.berths() {
		if b.Occupied {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}
