package story

import (
	"github.com/NickSchmahl/drift/world-api/internal/world"
)

// Chapter two teaches references between resources, count and the energy budget: a lab docks at
// the habitat, gets four solar arrays and a shield of its own, and has to hold through a shower.

const labPanels = 4

func chapterTwo() chapter {
	return chapter{
		title: "Kapitel 2 · Das Labor",
		steps: []step{
			stepImportHabitat(), stepDockLab(), stepLabPanels(), stepLabShield(), stepLabPower(),
			stepShieldOrder(), stepCommitLab(), stepStateList(), stepLabShower(),
		},
		complete: func(c *ctx) {
			c.mira(
				"Das Labor hat gehalten, und das Habitat auch. Was fiel, habe ich nachgebaut. Aus deinem Code.",
				"Gestern war es ein Schild. Heute sind es zwei Module, fünf Panels und zwei Schilde, und sie hängen aneinander. tofu kennt die Reihenfolge, weil du sie mit Referenzen hingeschrieben hast.",
			)
			c.milestone("Kapitel 2 abgeschlossen: Das Labor")
			if err := c.e.world.SetHazards(world.HazardsRandom); err != nil {
				c.milestone("Gefahren umschalten fehlgeschlagen: " + err.Error())
			}
		},
		freePlay: "Freies Spiel: Bau die Station aus, alles als Code. Kapitel 3 folgt.",
		recap: []string{
			"Eine Referenz wie `station_module.habitat.id` verbindet Ressourcen. tofu baut daraus die Reihenfolge.",
			"`count` baut mehrere gleiche Ressourcen aus einem Block, `count.index` unterscheidet sie.",
			"Jeder Schild zieht Energie. Reicht sie nicht, sagt es die Diagnose, bevor etwas gebaut wird.",
			"Ein `output` lässt den Code ausrechnen, was du sonst ablesen müsstest.",
			"Wo keine Referenz die Reihenfolge verrät, schreibt `depends_on` sie hin. Deshalb kamen im Schauer erst die Panels, dann der Schild.",
			"`tofu state list` zeigt alles, was tofu verwaltet.",
			"Vier kleine Panels fallen nicht auf einmal aus. Redundanz schlägt Größe.",
		},
	}
}

// --- what chapter two looks at ---

// lab returns the declared lab module docked at the habitat, or nil.
func (c *ctx) lab() *world.Object {
	for _, o := range c.snap.Objects {
		if o.Kind == world.KindModule && o.ModuleKind == "lab" && o.ParentID == habitat && o.Origin == world.OriginDeclared {
			return o
		}
	}
	return nil
}

// attached lists the declared objects of a kind on a module.
func (c *ctx) attached(kind world.Kind, module string) []*world.Object {
	var out []*world.Object
	for _, o := range c.snap.Objects {
		if o.Kind == kind && o.ModuleID == module && o.Origin == world.OriginDeclared {
			out = append(out, o)
		}
	}
	return out
}

func (c *ctx) labID() string {
	if l := c.lab(); l != nil {
		return l.ID
	}
	return ""
}

func (c *ctx) commits() int {
	if repo := c.snap.Reconcile.Repo; repo != nil {
		return repo.Commits
	}
	return 0
}

// --- steps ---

func stepImportHabitat() step {
	return step{
		id:        "import_habitat",
		objective: "Übernimm das Habitat in deinen Code: tofu import",
		enter: func(c *ctx) {
			// By day only the showers the story plans, until the chapter is done.
			if err := c.e.world.SetHazards(world.HazardsStory); err != nil {
				c.milestone("Gefahren umschalten fehlgeschlagen: " + err.Error())
			}
			c.e.p.Mark = c.commits()
			c.mira(
				"Neuigkeiten von der Basis: Die Drift-7 bekommt ein Labor. Der Bausatz kam mit der letzten Fähre und hängt angeleint neben dem Habitat.",
				"Ein neues Modul dockt an einem bestehenden an, hier am Habitat. Nur steht das Habitat in keinem Code. Die alte Crew hat es von Hand gebaut.",
				"Dein Code kann nur auf etwas zeigen, das er kennt. Übernimm zuerst das Habitat, wie gestern das Panel.",
			)
		},
		done: func(c *ctx) bool {
			h := c.object(habitat)
			return h != nil && h.Origin == world.OriginDeclared
		},
		hints: []string{
			"Wie hast du gestern das Panel übernommen, ohne es neu zu bauen?",
			"Ein Modul ist ein `station_module` mit `name` und `kind`. Erst den Block schreiben, dann `tofu import station_module.habitat mod-1`.",
			"Das Habitat hat die ID `mod-1`, heißt `habitat`, `kind = \"habitat\"` und hängt an keinem anderen Modul. Stimmt dein Block, zeigt `tofu plan` danach keine Änderung.",
		},
		situational: []situational{
			{when: toolError("module_not_empty"), text: "Halt! tofu wollte das Habitat abreißen. Dein Block passt nicht zur Wirklichkeit, und dann baut tofu neu. `tofu plan` zeigt mit „forces replacement“, welches Attribut schuld ist."},
		},
	}
}

func stepDockLab() step {
	return step{
		id:        "dock_lab",
		objective: "Dock das Labor am Habitat an, mit einer Referenz",
		enter: func(c *ctx) {
			c.mira(
				"Das Habitat steht im Code. Jetzt kann dein Code darauf zeigen.",
				"Das Labor ist ein `station_module` mit `kind = \"lab\"`. Es braucht `parent`, das Modul, an dem es andockt, und `port`, die Seite: north, east, south oder west.",
				"Tipp nicht `mod-1` ab. Schreib `station_module.habitat.id`. Das ist eine Referenz: tofu weiß dann, dass das Labor das Habitat braucht.",
			)
		},
		done: func(c *ctx) bool { return c.lab() != nil },
		hints: []string{
			"Wie sagst du tofu, an welchem Modul das Labor hängt, ohne eine ID hinzuschreiben?",
			"`parent = station_module.habitat.id` und zum Beispiel `port = \"east\"`. Dazu `name` und `kind = \"lab\"`.",
			"Eine Referenz ist TYP.NAME.ATTRIBUT. tofu liest daraus die Abhängigkeit und baut erst das Habitat, dann das Labor. `tofu graph` zeigt den Graphen als Text.",
		},
		situational: []situational{
			{when: toolError("port_occupied"), text: "An dieser Seite hängt schon etwas. Nimm einen anderen `port`."},
			{when: toolError("module_not_found"), text: "Dieses Modul gibt es nicht. Mit `station_module.habitat.id` kann das nicht passieren."},
			{when: planOnly, text: "Der Plan sieht gut aus? Dann `tofu apply`."},
		},
	}
}

func stepLabPanels() step {
	return step{
		id:        "lab_panels",
		objective: "Bau vier Solarpanels ans Labor, mit count",
		enter: func(c *ctx) {
			c.mira(
				"Das Labor ist angedockt. Dunkel und ohne Schild.",
				"Ein Schild braucht Energie, und die ist knapp: Das alte Panel liefert 50, dein Habitat-Schild zieht schon 40.",
				"Im Bausatz sind vier Panels mit je 15 Kapazität. Vier kleine statt einem großen: Trifft ein Brocken eins, laufen die anderen drei weiter.",
				"Vier gleiche Blöcke abtippen musst du nicht. Dafür gibt es `count`.",
			)
		},
		done: func(c *ctx) bool {
			id := c.labID()
			return id != "" && len(c.attached(world.KindSolarArray, id)) >= labPanels
		},
		hints: []string{
			"Was müsstest du ändern, wenn es zwölf Panels wären statt vier?",
			"`count = 4` in einem `station_solar_array`-Block baut vier. `count.index` zählt von 0 bis 3, zum Beispiel für den Namen: `name = \"lab-${count.index}\"`.",
			"Das Panel hängt am Labor: `module = station_module.lab.id`, dazu `capacity = 15`. Mit count wird die Ressource eine Liste, `station_solar_array.lab[0]` bis `[3]`.",
		},
		situational: []situational{
			{when: needsInit, text: "Einmal `tofu init`, dann klappt es."},
			{when: planOnly, text: "Vier zum Anlegen im Plan? Dann `tofu apply`."},
		},
	}
}

func stepLabShield() step {
	return step{
		id:        "lab_shield",
		objective: "Gib dem Labor einen eigenen Schild",
		enter: func(c *ctx) {
			c.mira(
				"Vier Panels. Siehst du die Energie oben? Mehr Erzeugung, gleicher Bedarf.",
				"Jetzt der Schild fürs Labor. Er hängt am Labor, also wieder eine Referenz. Rechne vorher: Ein Schild zieht Stärke durch zwei.",
			)
		},
		done: func(c *ctx) bool {
			id := c.labID()
			if id == "" {
				return false
			}
			for _, s := range c.attached(world.KindShield, id) {
				if s.Status != world.StatusUnpowered {
					return true
				}
			}
			return false
		},
		hints: []string{
			"Wie hast du gestern den Schild ans Habitat gehängt? Was ist heute anders?",
			"Ein `station_shield` mit `module = station_module.lab.id` und einer `strength`. Wie viel Energie frei ist, zeigt die Anzeige oben: Erzeugung minus Bedarf.",
			"Frei sind etwa 70: 50 vom alten Panel und 60 vom Labor, minus 40 für den Habitat-Schild. Stärke 80 braucht 40, das passt.",
		},
		situational: []situational{
			{when: toolError("energy_budget_exceeded"), text: "Die Diagnose rechnet es dir vor: Benötigt mehr, als frei ist. Senk `strength`, oder prüf, ob alle vier Panels heil sind."},
			{when: planOnly, text: "Plan passt? Dann `tofu apply`."},
		},
	}
}

func stepLabPower() step {
	return step{
		id:        "lab_power",
		objective: "Lass den Code ausrechnen, was die Laborpanels liefern: output",
		enter: func(c *ctx) {
			c.mira(
				"Der Schild steht. Kurze Frage, bevor es ins Logbuch geht: Was liefern die vier Panels zusammen?",
				"Du könntest oben ablesen oder im Kopf rechnen. Oder du lässt es den Code sagen. Dann stimmt es auch noch, wenn ein fünftes Panel dazukommt.",
			)
		},
		done: func(c *ctx) bool { return c.applied("block:output") },
		hints: []string{
			"Wo zeigt tofu nach einem `apply` Werte an, die du nicht selbst eingetippt hast?",
			"Ein `output`-Block: `output \"lab_power\" { value = ... }`. Nach `tofu apply` steht der Wert unten, später zeigt ihn `tofu output`.",
			"Alle Kapazitäten auf einmal: `station_solar_array.lab[*].capacity`. Zusammenzählen mit `sum(...)`. Also `value = sum(station_solar_array.lab[*].capacity)`.",
		},
		situational: []situational{
			{when: planOnly, text: "Ein Output landet erst mit `tofu apply` im State. Der Plan zeigt ihn als „Changes to Outputs“."},
		},
	}
}

func stepShieldOrder() step {
	return step{
		id:        "shield_order",
		objective: "Sag tofu, dass der Laborschild die Panels braucht: depends_on",
		enter: func(c *ctx) {
			c.mira(
				"Gut, jetzt steht es im Code und nicht nur in meinem Kopf. Etwas anderes macht mir Sorgen: Dein Laborschild zeigt auf das Labor, nicht auf die Panels.",
				"Fällt heute alles am Labor auf einmal, baue ich alles auf einmal neu. Was nicht voneinander abhängt, baut tofu gleichzeitig. Kommt der Schild vor den Panels dran, reicht die Energie nicht.",
				"Aus dem Code kann tofu das nicht ablesen. Du musst es hinschreiben.",
			)
		},
		done: func(c *ctx) bool { return c.applied("meta:depends_on") },
		hints: []string{
			"Woran erkennt tofu sonst, was zuerst gebaut werden muss?",
			"An Referenzen. Wo keine ist, hilft `depends_on = [...]` im Block des Laborschilds.",
			"`depends_on = [station_solar_array.lab]` meint alle vier Panels. `tofu apply` ändert dabei nichts an der Station, nur die Reihenfolge für später.",
		},
		situational: []situational{
			{when: planOnly, text: "„No changes“ ist hier richtig. Trotzdem `tofu apply`, damit es im State steht."},
		},
	}
}

func stepCommitLab() step {
	return step{
		id:        "commit_lab",
		objective: "Trag das Labor ins Logbuch ein: git commit",
		enter: func(c *ctx) {
			if c.commits() > c.e.p.Mark && c.snap.Reconcile.Repo != nil && c.snap.Reconcile.Repo.Clean {
				c.mira("Und schon im Logbuch. So mag ich das.")
				return
			}
			c.mira(
				"Fertig? Noch nicht ganz. Ich wende nur an, was im Logbuch steht.",
				"Solange das Labor nicht committet ist, setze ich mit dem Abgleich aus. Fällt heute Nacht etwas, baue ich es nicht nach.",
			)
		},
		done: func(c *ctx) bool {
			repo := c.snap.Reconcile.Repo
			return repo != nil && repo.Clean && repo.Commits > c.e.p.Mark
		},
		hints: []string{
			"Was sagt `git status`?",
			"`git add .` und dann `git commit -m \"Labor\"`. `git log --oneline` zeigt danach deine Einträge.",
		},
		situational: []situational{
			{when: dirtyAfterCommit, text: "Committet, aber es gibt noch offene Änderungen an .tf-Dateien. `git status` zeigt welche."},
			{when: reconcilerOffline, text: "Ich höre gerade nichts von meinem Abgleich in der Shell. Läuft der Shell-Container?"},
		},
	}
}

func stepStateList() step {
	return step{
		id:        "state_list",
		objective: "Zähl nach, was tofu verwaltet: tofu state list",
		enter: func(c *ctx) {
			c.mira(
				"Eingetragen. Weißt du noch, was alles in deinem Code steht? tofu weiß es.",
				"tofu führt Buch über alles, was es verwaltet: den State. Schau hinein.",
			)
		},
		done: func(c *ctx) bool { return c.seen(factTofuStateOK) },
		hints: []string{
			"Der State hat einen eigenen Befehl unter tofu. Wie heißt er?",
			"`tofu state list` zeigt alle Ressourcen, `tofu state show ADRESSE` eine im Detail, etwa `tofu state show 'station_solar_array.lab[0]'`.",
		},
	}
}

func stepLabShower() step {
	return step{
		id:        "lab_shower",
		objective: "Ein schwerer Schauer kommt. Halten beide Module?",
		enter: func(c *ctx) {
			c.mira(
				"Da ist er schon. Die Sensoren melden einen schweren Schauer, genau auf Habitat und Labor.",
				"Diesmal wirst du nichts flicken müssen. Dein Code steht im Logbuch, und ich halte Wache.",
			)
			lab := c.labID()
			if lab == "" {
				lab = habitat
			}
			hits := []world.ScriptedHit{
				{After: 1 * minute, Damage: 35, Target: lab},
				{After: 2 * minute, Damage: 30, Target: habitat},
				// Ein Brocken nimmt den Schild, dahinter die Trümmerwolke alle vier Panels:
				// MIRA muss alles am Labor neu bauen, in der Reihenfolge aus depends_on.
				{After: 3.5 * minute, Damage: 400, Target: lab},
			}
			for _, p := range c.attached(world.KindSolarArray, lab) {
				hits = append(hits, world.ScriptedHit{After: 3.5 * minute, Damage: 400, Target: p.ID})
			}
			hits = append(hits,
				world.ScriptedHit{After: 6 * minute, Damage: 40, Target: lab},
				world.ScriptedHit{After: 8 * minute, Damage: 400, Target: habitat})
			c.schedule(8*minute, 9*minute, hits...)
		},
		done:  func(c *ctx) bool { return c.seen(factShowerEnd) },
		hints: []string{"Zuschauen. Wenn etwas fällt, schau in `mira log`, was ich tue."},
	}
}
