package story

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/NickSchmahl/drift/world-api/internal/world"
)

// afterChapterOne sets up a world as chapter one leaves it: habitat shield and panel in code,
// the reconcile loop on, and the story complete.
func afterChapterOne(t *testing.T) (*world.World, *Engine) {
	t.Helper()
	return afterChapter(t, 0)
}

// afterChapter is afterChapterOne, with the story at the end of chapter index (0-based).
func afterChapter(t *testing.T, index int) (*world.World, *Engine) {
	t.Helper()
	cfg := world.DefaultConfig(1)
	cfg.Hazards = world.HazardsStory
	w, err := world.New(cfg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Create(world.Object{Kind: world.KindShield, Name: "habitat", ModuleID: habitat, Strength: 80}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Adopt(panel); err != nil {
		t.Fatal(err)
	}
	w.UnlockReconcile()
	if _, err := w.SetReconcile(true); err != nil {
		t.Fatal(err)
	}
	w.Heartbeat(world.RepoStatus{Clean: true, Commits: 3})
	if err := w.SetHazards(world.HazardsRandom); err != nil {
		t.Fatal(err)
	}

	p := newProgress()
	p.Chapter = index
	p.Step = len(campaign()[index].steps) - 1
	p.Complete = true
	p.Ever[factTofuInitOK] = true
	saved, _ := json.Marshal(p)
	st := &memStore{meta: map[string][]byte{}}
	e, err := New(w, st, saved)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go e.Run(ctx)
	return w, e
}

func TestChapterTwoFromStartToEnd(t *testing.T) {
	w, e := afterChapterOne(t)
	e.Sync()
	if s := e.State(); !s.Complete || s.Next != "Kapitel 2 · Das Labor" {
		t.Fatalf("Nach Kapitel 1 wird Kapitel 2 angeboten: %+v", s)
	}

	_ = e.Signal(signalNextChapter)
	wantStep(t, e, "import_habitat")
	if s := e.State(); s.Complete || s.Next != "" || s.Index != 1 || s.Chapter != "Kapitel 2 · Das Labor" {
		t.Fatalf("Kapitel 2 beginnt vorn: %+v", s)
	}
	if w.Sim().Hazards != world.HazardsStory {
		t.Fatal("Während Kapitel 2 kommen tagsüber nur geplante Schauer")
	}

	if _, err := w.Adopt(habitat); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "dock_lab")
	lab, err := w.Create(world.Object{Kind: world.KindModule, Name: "lab", ModuleKind: "lab", ParentID: habitat, Port: "east"})
	if err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "lab_panels")

	// Ohne die Panels reicht die Energie nicht: 50 erzeugt, 40 vergeben.
	_, err = w.Create(world.Object{Kind: world.KindShield, Name: "lab", ModuleID: lab.ID, Strength: 80})
	var we *world.Error
	if !errors.As(err, &we) || we.Code != "energy_budget_exceeded" {
		t.Fatalf("Energiebudget überschritten erwartet: %v", err)
	}
	for i := range labPanels {
		if _, err := w.Create(world.Object{Kind: world.KindSolarArray, Name: "lab-" + string(rune('0'+i)), ModuleID: lab.ID, Capacity: 15}); err != nil {
			t.Fatal(err)
		}
		if i < labPanels-1 {
			wantStep(t, e, "lab_panels")
		}
	}
	wantStep(t, e, "lab_shield")
	labShield := world.Object{Kind: world.KindShield, Name: "lab", ModuleID: lab.ID, Strength: 80}
	if _, err := w.Create(labShield); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "lab_power")

	const labTF = `resource "station_shield" "lab" {
  module   = station_module.lab.id
  strength = 80
}
`
	const outputTF = `output "lab_power" {
  value = sum(station_solar_array.lab[*].capacity)
}
`
	e.Command(Command{Line: "tofu plan", Exit: 0, Config: map[string]string{"labor.tf": labTF + outputTF}})
	wantStep(t, e, "lab_power")
	e.Command(Command{Line: "tofu apply -auto-approve", Exit: 0, Config: map[string]string{"labor.tf": labTF + outputTF}})
	wantStep(t, e, "shield_order")

	const orderedTF = `resource "station_shield" "lab" {
  module     = station_module.lab.id
  strength   = 80
  depends_on = [station_solar_array.lab]
}
`
	e.Command(Command{Line: "tofu apply -auto-approve", Exit: 1, Config: map[string]string{"labor.tf": orderedTF + outputTF}})
	wantStep(t, e, "shield_order")
	e.Command(Command{Line: "tofu apply -auto-approve", Exit: 0, Config: map[string]string{"labor.tf": orderedTF + outputTF}})
	wantStep(t, e, "commit_lab")
	if p := pages(e); !p["output"].Unlocked || !p["depends_on"].Unlocked || !p["splat"].Unlocked {
		t.Fatalf("Feldhandbuch: output, depends_on und Splat erwartet")
	}

	w.Heartbeat(world.RepoStatus{Clean: false, Commits: 4})
	wantStep(t, e, "commit_lab")
	w.Heartbeat(world.RepoStatus{Clean: true, Commits: 4})
	wantStep(t, e, "state_list")

	e.Command(Command{Line: "tofu state list", Exit: 0})
	wantStep(t, e, "lab_shower")
	if w.Sim().Warning == nil {
		w.Advance(1)
	}
	if w.Sim().Warning == nil {
		t.Fatal("Die Sensoren melden den Schauer")
	}

	// Der Schauer läuft; MIRA baut nach, was fällt, wie es die Schleife in der Shell täte.
	for range 20000 {
		e.Sync()
		if e.State().Complete {
			break
		}
		if w.Snapshot().Reconcile.Pending {
			added := 0
			// Wie tofu mit depends_on: erst die Panels, dann der Schild.
			for i := len(w.List(world.KindSolarArray)) - 1; i < labPanels; i++ {
				if _, err := w.Create(world.Object{Kind: world.KindSolarArray, Name: "lab", ModuleID: lab.ID, Capacity: 15}); err == nil {
					added++
				}
			}
			if len(w.List(world.KindShield)) < 2 {
				if _, err := w.Create(labShield); err == nil {
					added++
				}
			}
			w.ReportReconcile(world.ReconcileRun{OK: true, Added: added})
		}
		w.Advance(10)
	}
	if n := len(w.List(world.KindSolarArray)); n != labPanels+1 {
		t.Fatalf("Die Panels am Labor wurden zerstört und neu gebaut: %d Panels", n)
	}
	s := e.State()
	if !s.Complete || s.Next != chapterThree().title || len(s.Recap) == 0 {
		t.Fatalf("Kapitel 2 abgeschlossen, Kapitel 3 angeboten: %+v", s)
	}
	if w.Sim().Hazards != world.HazardsRandom {
		t.Fatal("Nach Kapitel 2 kommen die Schauer frei")
	}
}

func TestNextChapterOnlyWhenComplete(t *testing.T) {
	_, e, _ := setup(t)
	_ = e.Signal(signalNextChapter)
	wantStep(t, e, "arrival")
	if s := e.State(); s.Chapter != chapterOne().title {
		t.Fatalf("Kapitel 1 erwartet: %+v", s)
	}
}

func TestStateCommandIsAFact(t *testing.T) {
	got := commandFacts(Command{Line: "tofu state list", Exit: 0})
	if len(got) != 1 || got[0] != factTofuStateOK {
		t.Fatalf("tofu state list: %v", got)
	}
}
