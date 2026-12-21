package story

import (
	"errors"
	"fmt"

	"github.com/NickSchmahl/drift/world-api/internal/world"
)

// Texts may contain key placeholders that the client replaces with the player's keys:
// {key:device} {key:use} {key:build} {key:hint} {key:log}.

type chapter struct {
	title string
	steps []step
	// complete runs once after the last step.
	complete func(c *ctx)
	// freePlay is the objective after the chapter.
	freePlay string
	// recap sums up what the player learned, one line each.
	recap []string
}

type step struct {
	id        string
	objective string
	// enter runs when the step begins: lines of dialogue and actions in the world.
	enter func(c *ctx)
	done  func(c *ctx) bool
	// hints are tiered: a question, then a tool, then an explanation. Never the solution.
	hints []string
	// situational hints come first when their condition holds.
	situational []situational
}

type situational struct {
	when func(c *ctx) bool
	text string
}

// ctx is what a step sees: the world as it is now and the story's facts.
type ctx struct {
	e    *Engine
	snap world.Snapshot
}

func (c *ctx) mira(lines ...string) {
	for _, l := range lines {
		c.e.say("MIRA", l, "story")
	}
}

func (c *ctx) milestone(text string) { c.e.say("Station", text, "milestone") }

func (c *ctx) seen(fact string) bool { return c.e.p.Seen[fact] }
func (c *ctx) ever(fact string) bool { return c.e.p.Ever[fact] }

// applied says whether the code of the last successful tofu apply uses something, see coderead.
func (c *ctx) applied(fact string) bool { return c.e.p.Applied[fact] }

// shield returns a shield on the habitat with the given origin, or nil.
func (c *ctx) shield(origin world.Origin) *world.Object {
	for _, o := range c.snap.Objects {
		if o.Kind == world.KindShield && o.ModuleID == habitat && o.Origin == origin {
			return o
		}
	}
	return nil
}

func (c *ctx) object(id string) *world.Object {
	for _, o := range c.snap.Objects {
		if o.ID == id {
			return o
		}
	}
	return nil
}

func (c *ctx) schedule(lead, duration float64, hits ...world.ScriptedHit) {
	err := c.e.world.ScheduleShower(lead, duration, hits)
	var we *world.Error
	if errors.As(err, &we) && we.Code == "shower_pending" {
		return // a shower is already coming; the step waits for its end just as well
	}
	if err != nil {
		c.e.say("Station", "Sensoren gestört: "+err.Error(), "milestone")
	}
}

func (c *ctx) morningInt(key string) int {
	switch v := c.e.p.Morning[key].(type) {
	case int:
		return v
	case float64:
		return int(v)
	}
	return 0
}

func (c *ctx) morningLen(key string) int {
	if v, ok := c.e.p.Morning[key].([]string); ok {
		return len(v)
	}
	if v, ok := c.e.p.Morning[key].([]any); ok {
		return len(v)
	}
	return 0
}

// campaign is every chapter in order.
func campaign() []chapter { return []chapter{chapterOne(), chapterTwo(), chapterThree()} }

const (
	habitat = "mod-1"
	panel   = "sol-1"
	minute  = 60.0
)

func chapterOne() chapter {
	return chapter{
		title: "Kapitel 1 · Der erste Schild",
		steps: []step{
			stepArrival(), stepHandover(), stepBuildShield(), stepFirstShower(), stepCodeShield(),
			stepSecondShower(), stepReapply(), stepCommit(), stepReconcile(), stepSleep(), stepNight(),
			stepMorning(), stepImportPanel(),
		},
		complete: func(c *ctx) {
			c.mira(
				"Das Panel steht jetzt im Code. Wenn es fällt, baue ich es nach, wie den Schild.",
				"Ab jetzt kommen die Schauer, wann sie wollen, auch tagsüber. Ich halte Wache, solange dein Code stimmt.",
			)
			c.milestone("Kapitel 1 abgeschlossen: Der erste Schild")
			if err := c.e.world.SetHazards(world.HazardsRandom); err != nil {
				c.milestone("Gefahren umschalten fehlgeschlagen: " + err.Error())
			}
		},
		freePlay: "Freies Spiel. Kapitel 2 wartet: {key:menu} und dann „Weiter“.",
		recap: []string{
			"Von Hand Gebautes hält nur, solange jemand flickt.",
			"`tofu apply` baut, was im Code steht, und baut neu, was fehlt.",
			"`git commit` legt fest, was gelten soll. MIRA wendet nur Committetes an.",
			"Ein Abgleich, der immer wieder `apply` ausführt, hält die Station auch nachts.",
			"`tofu import` holt Bestehendes in den Code, ohne es neu zu bauen.",
		},
	}
}

func stepArrival() step {
	return step{
		id:        "arrival",
		objective: "Hol dein Gerät heraus: {key:device}",
		enter: func(c *ctx) {
			c.mira(
				"Guten Morgen. Ich bin MIRA, die Stations-KI der Drift-7. Willkommen an Bord.",
				"Du bist die neue Crew. Genauer gesagt: die ganze Crew. Die Vorgänger sind vor drei Wochen abgereist.",
				"Sie haben alles von Hand gebaut und nichts aufgeschrieben. Die Station läuft. Warum, weiß niemand so genau.",
				"Sieh dich um ({key:move}), und dann hol dein Gerät heraus.",
			)
		},
		done:  func(c *ctx) bool { return c.seen(factDeviceOpened) },
		hints: []string{"Das Gerät trägst du immer bei dir. Du holst es mit {key:device} heraus und steckst es genauso wieder weg."},
	}
}

func stepHandover() step {
	return step{
		id:        "handover",
		objective: "Lies die Übergabenotiz der alten Crew",
		enter: func(c *ctx) {
			c.mira(
				"Das ist dein Gerät: eine echte Shell, mit tofu, git, vim und nano. Was du hier tippst, passiert wirklich.",
				"Die alte Crew hat dir eine Notiz hinterlassen. Sie liegt in deinem Arbeitsordner.",
			)
		},
		done: func(c *ctx) bool { return c.seen(factReadHandover) },
		hints: []string{
			"Welche Dateien liegen in deinem Arbeitsordner? Dafür gibt es einen Befehl mit zwei Buchstaben.",
			"`ls` listet die Dateien auf, `cat DATEI` zeigt den Inhalt einer Datei.",
			"Die Notiz heißt UEBERGABE.md. Groß- und Kleinschreibung zählen in der Shell. Tipp den Anfang und drück Tab.",
		},
	}
}

func stepBuildShield() step {
	return step{
		id:        "build_shield",
		objective: "Bau einen Schild ans Habitat, schnell: Gerät weg, dann {key:build}",
		enter: func(c *ctx) {
			c.mira(
				"Sensoren! Ein Meteoritenschauer, in fünfzehn Minuten Stationszeit. Das Habitat hat keinen Schild.",
				"Die alte Crew hat Schilde mit dem Bauwerkzeug angeschweißt, wie in der Notiz. Das geht schnell. Steck das Gerät weg und bau einen.",
			)
			c.schedule(15*minute, 12*minute,
				world.ScriptedHit{After: 1 * minute, Damage: 25, Target: habitat},
				world.ScriptedHit{After: 3.5 * minute, Damage: 25, Target: habitat},
				world.ScriptedHit{After: 6 * minute, Damage: 25, Target: habitat},
				world.ScriptedHit{After: 8.5 * minute, Damage: 25, Target: habitat},
				world.ScriptedHit{After: 11 * minute, Damage: 400, Target: habitat},
			)
		},
		done: func(c *ctx) bool { return c.shield(world.OriginProvisional) != nil || c.seen(factShowerStart) },
		hints: []string{
			"Kannst du bauen, während du das Gerät in der Hand hältst?",
			"Steck das Gerät weg ({key:device}). Stell dich ins Habitat und öffne das Bauwerkzeug mit {key:build}.",
			"Das Bauwerkzeug schweißt einen Notschild an das Modul, in dem du stehst. Der kostet Energie, die das Panel liefert.",
		},
	}
}

func stepFirstShower() step {
	return step{
		id:        "first_shower",
		objective: "Halte das Habitat dicht: Bei Treffern {key:use} gedrückt halten zum Flicken",
		enter: func(c *ctx) {
			if c.shield(world.OriginProvisional) == nil && c.shield(world.OriginDeclared) == nil {
				c.mira("Kein Schild? Dann trifft es die Hülle. Flick, was du kannst, mit {key:use}!")
				return
			}
			c.mira(
				"Der Notschild steht. Er ist nur angeschweißt, also hält er nicht viel aus.",
				"Wenn er getroffen wird: Stell dich ins Habitat und halte {key:use} gedrückt, dann flickst du ihn.",
			)
		},
		done: func(c *ctx) bool { return c.seen(factShowerEnd) },
		hints: []string{
			"Siehst du, wie viel der Schild noch hat? Getroffenes leuchtet rot auf.",
			"Im Habitat stehen und {key:use} gedrückt halten flickt das am stärksten beschädigte Teil.",
		},
	}
}

func stepCodeShield() step {
	return step{
		id:        "code_shield",
		objective: "Schreib den Schild als Code und bau ihn mit tofu",
		enter: func(c *ctx) {
			c.mira(
				"Vorbei. Und der Notschild auch. Den letzten Brocken hätte keine Schweißnaht gehalten.",
				"Heute Nacht schläfst du. Dann flickt niemand. Was von Hand gebaut ist, kennt nur, wer es gebaut hat.",
				"Schreib den Schild als Code. Dann steht irgendwo, was sein soll, und nicht nur, was gerade ist.",
				"In main.tf habe ich schon angefangen: Dort steht, mit wem tofu spricht. Der Schild fehlt noch.",
			)
		},
		done: func(c *ctx) bool { return c.shield(world.OriginDeclared) != nil },
		hints: []string{
			"Ein Schild als Code ist ein resource-Block. Weißt du, wie die Ressource heißt und was sie braucht? `cat main.tf` zeigt den Provider.",
			"Die Ressource heißt `station_shield`. Sie braucht `module` (das Habitat hat die ID `mod-1`) und `strength` von 1 bis 100. `tofu plan` sagt dir, ob tofu sie versteht.",
			"Leg eine Datei an, zum Beispiel mit `nano schild.tf`. Ein Block sieht so aus: resource \"TYP\" \"NAME\" { attribut = wert }. Dann einmal `tofu init`, danach `tofu plan` und `tofu apply`. Stärke 80 braucht 40 Energie, das Panel liefert 50.",
		},
		situational: []situational{
			{when: needsInit, text: "tofu kennt den Provider noch nicht. Einmal `tofu init` in deinem Arbeitsordner, dann klappen plan und apply."},
			{when: toolError("energy_budget_exceeded"), text: "Die Diagnose sagt es: Die Energie reicht nicht. Ein Schild braucht Stärke / 2, das Panel liefert höchstens 50. Senk `strength`."},
			{when: toolError("module_not_found"), text: "Dieses Modul gibt es nicht. Das Habitat hat die ID `mod-1`."},
			{when: planOnly, text: "Der Plan sieht gut aus? Dann bau es: `tofu apply`, und mit `yes` bestätigen."},
		},
	}
}

func stepSecondShower() step {
	return step{
		id:        "second_shower",
		objective: "Ein zweiter Schauer kommt. Sieh zu, was dein Code-Schild aushält",
		enter: func(c *ctx) {
			c.mira(
				"Gut. Der Schild steht, und er steht im Code. Siehst du die Markierung? Kein Flackern mehr.",
				"Die Sensoren melden den nächsten Schauer. Größere Brocken diesmal. Schau einfach zu.",
			)
			c.schedule(10*minute, 6*minute,
				world.ScriptedHit{After: 1 * minute, Damage: 30, Target: habitat},
				world.ScriptedHit{After: 3 * minute, Damage: 40, Target: habitat},
				world.ScriptedHit{After: 5 * minute, Damage: 400, Target: habitat},
			)
		},
		done:  func(c *ctx) bool { return c.seen(factShowerEnd) },
		hints: []string{"Hier gibt es nichts zu tun. Manchmal ist Zuschauen die Lektion."},
	}
}

func stepReapply() step {
	return step{
		id:        "reapply",
		objective: "Bau den Schild aus deinem Code wieder auf",
		enter: func(c *ctx) {
			if c.shield(world.OriginDeclared) != nil {
				c.mira("Der Schild hat gehalten. Stärker als gedacht. Trotzdem: Was, wenn nicht?")
				return
			}
			c.mira(
				"Der Schild ist weg. Aber dein Code ist noch da.",
				"Code baut nichts von allein nach. Er beschreibt, was sein soll. Jemand muss die Welt damit abgleichen.",
			)
		},
		done: func(c *ctx) bool { return c.shield(world.OriginDeclared) != nil },
		hints: []string{
			"Dein Code hat sich nicht geändert. Was sagt `tofu plan` jetzt?",
			"`tofu plan` merkt, dass der Schild fehlt, und will ihn neu anlegen. `tofu apply` baut ihn.",
			"tofu vergleicht drei Dinge: deinen Code, den letzten bekannten Stand (State) und die echte Station. Fehlt etwas, das im Code steht, legt apply es neu an.",
		},
		situational: []situational{
			{when: toolError("energy_budget_exceeded"), text: "Zu wenig Energie. Zieht noch ein anderer Schild Strom? `tofu plan` und das Logbuch ({key:log}) zeigen es."},
		},
	}
}

func stepCommit() step {
	return step{
		id:        "commit",
		objective: "Trag deinen Schild ins Logbuch ein: git commit",
		enter: func(c *ctx) {
			c.mira(
				"Und nachts? Da schläfst du, und niemand tippt `tofu apply`.",
				"Das kann ich übernehmen. Aber ich halte mich an das Logbuch, und dein Logbuch ist das git-Repository in deinem Arbeitsordner.",
				"Ich wende nur an, was committet ist. Halbfertiges fasse ich nicht an.",
			)
			c.e.world.UnlockReconcile()
		},
		done: func(c *ctx) bool {
			repo := c.snap.Reconcile.Repo
			return repo != nil && repo.Clean && repo.Commits >= 2
		},
		hints: []string{
			"Was sagt `git status` über deine Dateien?",
			"`git add schild.tf` merkt die Datei vor, `git commit -m \"Schild als Code\"` trägt sie ein. `git log` zeigt danach deinen Eintrag.",
			"git speichert Stände nur, wenn du sie committest. Erst dann gibt es sie im Logbuch, und erst dann kann ich mich darauf verlassen.",
		},
		situational: []situational{
			{when: dirtyAfterCommit, text: "Du hast committet, aber es gibt noch Änderungen an .tf-Dateien, die nicht im Logbuch stehen. `git status` zeigt welche."},
			{when: reconcilerOffline, text: "Ich höre gerade nichts von meinem Abgleich-Programm in der Shell. Läuft der Shell-Container? Notfalls `docker compose up -d --build`."},
		},
	}
}

func stepReconcile() step {
	return step{
		id:        "reconcile",
		objective: "Schalte MIRAs Abgleich ein",
		enter: func(c *ctx) {
			c.mira(
				"Eingetragen. Jetzt kann ich übernehmen: Alle paar Sekunden schaue ich nach, ob die Station zu deinem Code passt. Wenn nicht, führe ich `tofu apply` aus.",
				"Kein Zauber: Mein Abgleich ist ein kleines Skript in deiner Shell. Lies es ruhig. Einschalten musst du ihn selbst.",
			)
		},
		done: func(c *ctx) bool { return c.snap.Reconcile.Enabled },
		hints: []string{
			"Frag mich, was ich kann: `mira help`.",
			"`mira reconcile on` schaltet den Abgleich ein, `mira status` zeigt, was ich gerade tue.",
			"Der Abgleich ist eine Schleife, die `tofu apply` ausführt, sobald etwas fehlt. Was sie tut, steht in `mira log`. Den Code siehst du mit `cat $(which mira-reconciler)`.",
		},
	}
}

func stepSleep() step {
	return step{
		id:        "sleep",
		objective: "Leg dich in deine Koje: Stell dich davor und drück {key:use}",
		enter: func(c *ctx) {
			c.mira(
				"Der Abgleich läuft. Es ist spät, und du hattest einen langen ersten Tag.",
				"Leg dich hin. Ich halte Wache. Deine Koje steht im Habitat an der linken Wand.",
			)
		},
		done: func(c *ctx) bool { return c.seen(factSleep) },
		hints: []string{
			"Die Kojen stehen im Habitat an der Wand links hinten. Stell dich direkt davor.",
			"Wenn du nah genug dran bist, erscheint „{key:use} Schlafen“. Halte dann {key:use}.",
		},
	}
}

func stepNight() step {
	return step{
		id:        "night",
		objective: "Schlaf. MIRA hält Wache",
		done:      func(c *ctx) bool { return c.seen(factMorning) },
	}
}

func stepMorning() step {
	return step{
		id:        "morning",
		objective: "Lies den Morgenbericht im Logbuch: {key:log}",
		enter: func(c *ctx) {
			hits, rebuilt, lost := c.morningInt("hits"), c.morningInt("rebuilt"), c.morningLen("destroyed")
			c.mira(fmt.Sprintf("Guten Morgen. Die Nacht war unruhig: %d Einschläge.", hits))
			switch {
			case rebuilt > 0:
				c.mira(fmt.Sprintf("Dein Schild ist %d-mal gefallen, und ich habe ihn %d-mal neu gebaut. Mit deinem Code, ohne dich zu wecken.", lost, rebuilt))
			case lost == 0:
				c.mira("Der Schild hat alles gehalten. Ich musste nicht einmal eingreifen. Aber ich war bereit.")
			default:
				c.mira("Ich konnte nicht alles nachbauen. Das Logbuch sagt, warum.")
			}
			if c.object(panel) == nil {
				c.mira("Das Solarpanel ist weg. Es stand in keinem Code, also konnte ich es nicht ersetzen.")
			}
			c.mira("Das ist der Unterschied: Was als Code im Logbuch steht, kommt zurück. Was von Hand gebaut ist, nicht.")
		},
		done:  func(c *ctx) bool { return c.seen(factLogbookOpened) },
		hints: []string{"Das Logbuch der Station öffnest du mit {key:log}. Der Morgenbericht steht ganz unten."},
	}
}

func stepImportPanel() step {
	return step{
		id:        "import_panel",
		objective: "Übernimm das Solarpanel der alten Crew in deinen Code: tofu import",
		enter: func(c *ctx) {
			c.mira(
				"Eins noch. Das Solarpanel stammt von der alten Crew. Es steht in keinem Code.",
				"Wird es getroffen, wenn dein Schild gerade fällt, ist es für immer weg, und mit ihm der Strom für den Schild.",
				"Neu bauen musst du es nicht. Man kann Bestehendes in den Code übernehmen: `tofu import`.",
			)
		},
		done: func(c *ctx) bool {
			for _, o := range c.snap.Objects {
				if o.Kind == world.KindSolarArray && o.Origin == world.OriginDeclared {
					return true
				}
			}
			return false
		},
		hints: []string{
			"Wie sagst du tofu, dass etwas schon existiert, statt es neu zu bauen?",
			"Erst einen Block schreiben, der das Panel beschreibt: `station_solar_array` mit `name`, `module` und `capacity`, wie es heute ist. Dann `tofu import ADRESSE ID`.",
			"Das Panel hat die ID `sol-1`, heißt `east`, hängt an `mod-1` und hat Kapazität 50. Nach dem Import zeigt `tofu plan` keine Änderung, wenn dein Block stimmt. Danach committen.",
		},
		situational: []situational{
			{when: needsInit, text: "Einmal `tofu init`, dann klappt auch der Import."},
		},
	}
}

// --- conditions for situational hints ---

func needsInit(c *ctx) bool { return c.e.p.LastFailed && !c.ever(factTofuInitOK) }

func toolError(code string) func(c *ctx) bool {
	return func(c *ctx) bool { return c.e.p.LastToolError == code }
}

func planOnly(c *ctx) bool {
	return c.seen(factTofuPlanOK) && !c.seen(factTofuApplyOK) && !c.e.p.LastFailed
}

func dirtyAfterCommit(c *ctx) bool {
	repo := c.snap.Reconcile.Repo
	return c.seen(factGitCommitOK) && repo != nil && !repo.Clean
}

func reconcilerOffline(c *ctx) bool { return !c.snap.Reconcile.Online }
