package story

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/NickSchmahl/drift/world-api/internal/world"
)

func TestChapterThreeFromStartToEnd(t *testing.T) {
	w, e := afterChapter(t, 1)
	e.Sync()
	if s := e.State(); !s.Complete || s.Next != chapterThree().title {
		t.Fatalf("Nach Kapitel 2 wird Kapitel 3 angeboten: %+v", s)
	}
	_ = e.Signal(signalNextChapter)
	wantStep(t, e, "ferry_contact")
	if w.Sim().Hazards != world.HazardsStory {
		t.Fatal("Während Kapitel 3 kommen tagsüber nur geplante Schauer")
	}
	f := w.FerryState()
	if f == nil || !slices.Equal(f.Passengers, ferryPassengers) {
		t.Fatalf("Fähre im Anflug erwartet: %+v", f)
	}

	// Gelesen wird über das Bordsystem der Fähre; der Provider zählt das in der Welt.
	if _, err := w.ReadManifest(); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "dock")
	dock, err := w.Create(world.Object{Kind: world.KindModule, Name: "dock", ModuleKind: "dock", ParentID: habitat, Port: "south"})
	if err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "dock")
	if _, err := w.Create(world.Object{Kind: world.KindAirlock, ModuleID: dock.ID}); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "airlock_guard")

	dockTF := `resource "station_airlock" "dock" {
  module = station_module.dock.id

  lifecycle {
    prevent_destroy = true
  }
}
`
	e.Command(Command{Line: "tofu plan", Exit: 0, Config: map[string]string{"dock.tf": dockTF}})
	wantStep(t, e, "airlock_guard")
	e.Command(Command{Line: "tofu apply -auto-approve", Exit: 0, Config: map[string]string{"dock.tf": dockTF}})
	wantStep(t, e, "berths")

	// 50 erzeugt, 40 vergeben: Vier Kojen brauchen 8.
	for i, name := range ferryPassengers {
		if _, err := w.Create(world.Object{Kind: world.KindBerth, ModuleID: habitat, Occupant: name}); err != nil {
			t.Fatal(err)
		}
		if i < len(ferryPassengers)-1 {
			wantStep(t, e, "berths")
		}
	}
	wantStep(t, e, "one_leaves")
	f = w.FerryState()
	if !f.Docked || slices.Contains(f.Passengers, leaving) {
		t.Fatalf("Angedockt, Oskar wieder an Bord: %+v", f)
	}
	for _, b := range w.List(world.KindBerth) {
		if b.Occupied == (b.Occupant == leaving) {
			t.Errorf("Koje %s: belegt %v", b.Occupant, b.Occupied)
		}
	}

	// Mit for_each baut tofu nur Oskars Koje ab.
	for _, b := range w.List(world.KindBerth) {
		if b.Occupant == leaving {
			if err := w.Delete(b.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	wantStep(t, e, "one_leaves") // erst, wenn das apply durch ist
	e.Command(Command{Line: "tofu apply -auto-approve", Exit: 0})
	wantStep(t, e, "mk2_swap")
	if !achieved(e)["one_aboard"].Unlocked {
		t.Error("Erfolg „Einer bleibt an Bord“ erwartet")
	}
	if !w.Snapshot().Dust {
		t.Fatal("Staubstrom erwartet")
	}

	// Der Mk2 braucht 60, während des Tauschs zusätzlich zum alten: 2 frei.
	_, err = w.Create(world.Object{Kind: world.KindShield, Name: "habitat", ModuleID: habitat, Strength: 80, Model: world.ModelMk2})
	wantCode(t, err, "energy_budget_exceeded")
	e.ToolError("energy_budget_exceeded")
	if h := e.Hint(); !strings.Contains(h.Text, "power_for") {
		t.Errorf("Hinweis zum Rechnen erwartet: %s", h.Text)
	}
	if _, err := w.Create(world.Object{Kind: world.KindSolarArray, ModuleID: habitat, Capacity: 100}); err != nil {
		t.Fatal(err)
	}

	// create_before_destroy: erst der Mk2, dann geht der alte.
	swapTF := `resource "station_shield" "habitat" {
  module   = station_module.habitat.id
  strength = 80
  model    = "mk2"

  lifecycle {
    create_before_destroy = true
  }
}
`
	old := w.List(world.KindShield)[0]
	mk2, err := w.Create(world.Object{Kind: world.KindShield, Name: "habitat", ModuleID: habitat, Strength: 80, Model: world.ModelMk2})
	if err != nil {
		t.Fatal(err)
	}
	w.Advance(60)
	wantStep(t, e, "mk2_swap")
	w.Advance(60)
	if o, _ := w.Get(mk2.ID); o.Status != world.StatusOnline {
		t.Fatalf("Mk2 nach zwei Minuten: %s", o.Status)
	}
	if err := w.Delete(old.ID); err != nil {
		t.Fatal(err)
	}
	e.Command(Command{Line: "tofu apply -auto-approve", Exit: 0, Config: map[string]string{"dock.tf": dockTF, "habitat.tf": swapTF}})
	e.Sync()
	s := e.State()
	if !s.Complete || s.Next != "" || len(s.Recap) == 0 {
		t.Fatalf("Kapitel 3 abgeschlossen: %+v", s)
	}
	if w.DustHits() != 0 || w.Snapshot().Dust {
		t.Errorf("Staub: %d Treffer, läuft noch: %v", w.DustHits(), w.Snapshot().Dust)
	}
	if !achieved(e)["gapless"].Unlocked {
		t.Error("Erfolg „Lückenlos“ erwartet")
	}
	if w.Sim().Hazards != world.HazardsRandom {
		t.Fatal("Nach Kapitel 3 kommen die Schauer frei")
	}
	p := pages(e)
	for _, id := range []string{"prevent_destroy", "create_before_destroy"} {
		if !p[id].Unlocked {
			t.Errorf("Feldhandbuch: %s erwartet", id)
		}
	}

	// Ein weiteres next_chapter ändert nichts.
	_ = e.Signal(signalNextChapter)
	e.Sync()
	if got := e.State(); !got.Complete || got.Chapter != s.Chapter {
		t.Fatalf("Nach dem letzten Kapitel bleibt es beim freien Spiel: %+v", got)
	}
}

// Without create_before_destroy the dust finds the gap; MIRA says why, and there is no "Lückenlos".
func TestChapterThreeGapHint(t *testing.T) {
	w, e := afterChapter(t, 2)
	cfg := map[string]string{"habitat.tf": "resource \"station_shield\" \"habitat\" {\n  model = \"mk2\"\n}\n"}
	e.call(func() { e.p.Complete = false }) // vom Ende von Kapitel 3 zurück in den letzten Schritt
	w.FerryArrives(ferryPassengers, []string{"shield_mk2"})
	if _, err := w.Create(world.Object{Kind: world.KindSolarArray, ModuleID: habitat, Capacity: 100}); err != nil {
		t.Fatal(err)
	}
	dock, _ := w.Create(world.Object{Kind: world.KindModule, ModuleKind: "dock", ParentID: habitat, Port: "south"})
	if _, err := w.Create(world.Object{Kind: world.KindAirlock, ModuleID: dock.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Create(world.Object{Kind: world.KindBerth, ModuleID: habitat, Occupant: "juno"}); err != nil {
		t.Fatal(err)
	}
	if err := w.FerryDock(); err != nil {
		t.Fatal(err)
	}
	e.call(func() { e.enter() })
	if !w.Snapshot().Dust {
		t.Fatal("Staubstrom erwartet")
	}
	old := w.List(world.KindShield)[0]
	if err := w.Delete(old.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Create(world.Object{Kind: world.KindShield, ModuleID: habitat, Strength: 80, Model: world.ModelMk2}); err != nil {
		t.Fatal(err)
	}
	w.Advance(30)
	if h := e.Hint(); !strings.Contains(h.Text, "create_before_destroy") {
		t.Errorf("Hinweis auf create_before_destroy erwartet: %s", h.Text)
	}
	w.Advance(90)
	e.Command(Command{Line: "tofu apply -auto-approve", Exit: 0, Config: cfg})
	e.Sync()
	if !e.State().Complete {
		t.Fatal("Kapitel 3 abgeschlossen, auch mit Lücke")
	}
	if achieved(e)["gapless"].Unlocked {
		t.Error("Kein „Lückenlos“ mit Staubtreffern")
	}
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var we *world.Error
	if !errors.As(err, &we) || we.Code != code {
		t.Fatalf("Fehler %s erwartet, bekommen %v", code, err)
	}
}
