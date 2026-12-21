package story

import (
	"fmt"
	"strings"

	"github.com/NickSchmahl/drift/world-api/internal/world"
)

// Achievements from the concept, as far as the world can see them. Each is unlocked once per game.
// They watch the same inputs as the story: the logbook, the commands the shell reports, the world.

// Achievement is what the client lists and announces.
type Achievement struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	// Text says how it is earned. Hidden achievements show it only once unlocked.
	Text     string `json:"text"`
	Unlocked bool   `json:"unlocked"`
	// Anti marks achievements nobody should be proud of.
	Anti bool `json:"anti,omitempty"`
	// Hidden achievements have no title or text yet; the client only counts them.
	Hidden bool `json:"hidden,omitempty"`
}

type achievementDef struct {
	id, title, text string
	hidden, anti    bool
	// chapter is the index of the chapter the achievement belongs to. It stays hidden until
	// the story gets there, so the list doesn't give away later chapters.
	chapter int
}

// Counter names in progress.Counts.
const (
	countRepairs     = "repairs"
	countHandLost    = "provisional_lost"
	countCalmNights  = "calm_nights"
	clickOpsBaronMin = 10
	tinkererMin      = 10
	calmNightsMin    = 3
	janitorMin       = 5
	redundantPanels  = 4
)

var achievementDefs = []achievementDef{
	{id: "first_plan", title: "Erster grüner Plan", text: "`tofu plan` läuft ohne Fehler durch."},
	{id: "first_code", title: "Aufgeschrieben", text: "Den ersten Schild als Code gebaut."},
	{id: "first_commit", title: "Ins Logbuch", text: "Der erste eigene `git commit`."},
	{id: "night_no_loss", title: "Nichts verloren", text: "Eine Nacht ohne Verlust überstanden."},
	{id: "calm_nights", title: "Schlafwandlerin", text: fmt.Sprintf("%d Nächte hintereinander ohne Verlust.", calmNightsMin)},
	{id: "tinkerer", title: "Flickschusterin", text: fmt.Sprintf("%d-mal von Hand geflickt. Geht auch anders.", tinkererMin)},
	{id: "archaeologist", title: "Archäologin", text: "Alles von der alten Crew in den Code übernommen."},
	{id: "janitor", title: "Hausmeisterin", text: fmt.Sprintf("Die ganze Station steht im Code, mindestens %d Teile.", janitorMin)},
	{id: "redundant", title: "Redundanz", text: fmt.Sprintf("%d Solarpanels an einem Modul.", redundantPanels)},
	{id: "behind_scenes", title: "Hinter den Kulissen", text: "MIRAs Abgleich-Skript gelesen.", hidden: true},
	{id: "clickops_baron", title: "ClickOps-Baron", text: fmt.Sprintf("%d Provisorien verloren. Von Hand gebaut hält nicht.", clickOpsBaronMin), hidden: true, anti: true},

	// How a tool was used. See tofuCalls.
	{id: "tests_green", title: "Grüner Test", text: "Das erste `tofu test` ohne Fehler."},
	{id: "expected_red", title: "Rot war gewollt", text: "Ein Test mit `expect_failures`, der besteht."},
	{id: "rtfm", title: "RTFM", text: "Nachgelesen, was der Provider kann: `tofu providers schema` oder `tofu metadata functions`."},
	{id: "read_first", title: "Erst lesen, dann schreiben", text: "`-refresh-only` vor dem nächsten `apply`."},
	{id: "one_aboard", title: "Einer bleibt an Bord", text: "Die Passagierliste wurde kürzer, und tofu wollte keine belegte Koje abreißen.", chapter: 2},
	{id: "gapless", title: "Lückenlos", text: "Den Habitat-Schild getauscht, ohne dass der Staub das Habitat traf: erst der neue, dann weg mit dem alten.", chapter: 2},
	{id: "moved_no_demolition", title: "Umzug ohne Abriss", text: "Mit einem `moved`-Block angewendet, ohne dass etwas abgerissen wurde."},
	{id: "let_go", title: "Loslassen", text: "Etwas mit `removed` abgegeben, ohne es zu zerstören."},
	{id: "scrap_collector", title: "Schrottsammlerin", text: fmt.Sprintf("%d Teile mit `import`-Blöcken in einem `apply` übernommen.", scrapCollectorMin)},
	{id: "typo_detective", title: "Tippfehler-Detektivin", text: "Erst in `tofu console` ausprobiert, dann angewendet.", hidden: true},
	{id: "by_hand", title: "Handarbeit", text: "`tofu state mv` benutzt. Geht, aber MIRA zieht die Augenbraue hoch.", hidden: true},
	{id: "keyhole", title: "Schlüssellochchirurgin", text: "`-target` mitten im Meteoritenschauer.", hidden: true},
	{id: "not_terraform", title: "Kein Terraform", text: "Etwas benutzt, das nur OpenTofu kann: `.tofu`-Datei, frühe Auswertung oder State-Verschlüsselung.", hidden: true},
	{id: "experiment", title: "Ins Experiment", text: "Eine experimentelle Funktion von tofu ausprobiert: `-lint` oder Symbol-Bibliotheken.", hidden: true},
	{id: "old_hand", title: "Alter Hase", text: "`tofu taint` benutzt. Veraltet, `-replace` ist der Nachfolger.", hidden: true, anti: true},
	{id: "provisioner", title: "Provisorischer Provisioner", text: "Einen `local-exec`-Provisioner angewendet. Läuft einmal, dann nie wieder.", hidden: true, anti: true},
}

func init() {
	// One achievement per complete group in the field handbook, and one for all of it.
	for _, g := range handbookGroups {
		achievementDefs = append(achievementDefs, achievementDef{id: g.achievement, title: g.achievementTitle,
			text: "Alle Seiten im Feldhandbuch unter „" + g.title + "“."})
	}
	achievementDefs = append(achievementDefs, achievementDef{id: "handbook_complete", title: "Das ganze Handbuch",
		text: "Jede Seite im Feldhandbuch, die ein Häkchen haben kann."})
}

func achievementByID(id string) *achievementDef {
	for i := range achievementDefs {
		if achievementDefs[i].id == id {
			return &achievementDefs[i]
		}
	}
	return nil
}

// achievements lists all, unlocked or not, for the client.
func (e *Engine) achievements() []Achievement {
	out := make([]Achievement, 0, len(achievementDefs))
	for _, d := range achievementDefs {
		a := Achievement{ID: d.id, Title: d.title, Text: d.text, Unlocked: e.p.Achieved[d.id], Anti: d.anti}
		if !a.Unlocked && (d.hidden || d.chapter > e.p.Chapter) {
			a.Title, a.Text, a.Hidden = "???", "Noch nicht entdeckt.", true
		}
		out = append(out, a)
	}
	return out
}

func (e *Engine) unlock(id string) {
	if e.p.Achieved[id] || achievementByID(id) == nil {
		return
	}
	e.p.Achieved[id] = true
}

func (e *Engine) count(name string, by int) int {
	e.p.Counts[name] += by
	return e.p.Counts[name]
}

// achievementsFromLog looks at one logbook entry.
func (e *Engine) achievementsFromLog(l world.LogEntry) {
	switch l.Type {
	case world.LogCreated:
		if fmt.Sprint(l.Data["origin"]) == string(world.OriginDeclared) {
			if o := e.objectByID(fmt.Sprint(l.Data["id"])); o != nil && o.Kind == world.KindShield {
				e.unlock("first_code")
			}
		}
	case world.LogRepaired:
		if e.count(countRepairs, 1) >= tinkererMin {
			e.unlock("tinkerer")
		}
	case world.LogDestroyed:
		if fmt.Sprint(l.Data["origin"]) == string(world.OriginProvisional) {
			e.handLost()
		}
	case world.LogVanished:
		e.handLost()
	case world.LogDeleted:
		e.count(countCmdDeleted, 1)
	case world.LogAdopted:
		e.count(countCmdAdopted, 1)
	case world.LogMorning:
		if lost := morningLost(l.Data); lost == 0 {
			e.unlock("night_no_loss")
			if e.count(countCalmNights, 1) >= calmNightsMin {
				e.unlock("calm_nights")
			}
		} else {
			e.p.Counts[countCalmNights] = 0
		}
	}
}

func (e *Engine) handLost() {
	if e.count(countHandLost, 1) >= clickOpsBaronMin {
		e.unlock("clickops_baron")
	}
}

// achievementsFromWorld looks at the station as it is now.
func (e *Engine) achievementsFromWorld(snap world.Snapshot) {
	legacy, declared := 0, 0
	panels := map[string]int{}
	for _, o := range snap.Objects {
		switch o.Origin {
		case world.OriginLegacy:
			legacy++
		case world.OriginDeclared:
			declared++
			if o.Kind == world.KindSolarArray {
				panels[o.ModuleID]++
			}
		}
	}
	if legacy == 0 && e.p.Ever[factAdopted] {
		e.unlock("archaeologist")
	}
	if declared >= janitorMin && declared == len(snap.Objects) {
		e.unlock("janitor")
	}
	for _, n := range panels {
		if n >= redundantPanels {
			e.unlock("redundant")
		}
	}
}

// achievementsFromCommand looks at a command line the player ran.
func (e *Engine) achievementsFromCommand(c Command, facts []string) {
	for _, f := range facts {
		switch f {
		case factTofuPlanOK:
			e.unlock("first_plan")
		case factGitCommitOK:
			e.unlock("first_commit")
		}
	}
	if c.Exit == 0 && strings.Contains(c.Line, "mira-reconciler") {
		for _, seg := range segmentSplit.Split(c.Line, -1) {
			if args := strings.Fields(seg); len(args) > 0 && readers[args[0]] {
				e.unlock("behind_scenes")
			}
		}
	}
}

func (e *Engine) objectByID(id string) *world.Object {
	for _, o := range e.world.Snapshot().Objects {
		if o.ID == id {
			return o
		}
	}
	return nil
}

// morningLost counts what the night destroyed, from the morning report's data.
func morningLost(data map[string]any) int {
	switch v := data["destroyed"].(type) {
	case []string:
		return len(v)
	case []any:
		return len(v)
	}
	return 0
}
