package world

import (
	"slices"
	"testing"
)

// ferryWorld: habitat mod-1 with a shield, a dock mod-2 with airlock, 100 more energy, ferry in range.
func ferryWorld(t *testing.T) *World {
	t.Helper()
	w, _ := newWorld(t, 1)
	mustCreate(t, w, Object{Kind: KindSolarArray, ModuleID: "mod-1", Capacity: 100})
	mustCreate(t, w, Object{Kind: KindShield, Name: "habitat", ModuleID: "mod-1", Strength: 80})
	mustCreate(t, w, Object{Kind: KindModule, Name: "dock", ModuleKind: "dock", ParentID: "mod-1", Port: "south"})
	w.FerryArrives([]string{"juno", "oskar", "tamsin", "ilka"}, []string{"shield_mk2"})
	return w
}

func TestAirlockAndBerthRules(t *testing.T) {
	w := ferryWorld(t)
	_, err := w.Create(Object{Kind: KindAirlock, ModuleID: "mod-1"})
	wantCode(t, err, "wrong_module_kind")
	if err := w.FerryDock(); err == nil {
		t.Fatal("Andocken ohne Schleuse")
	}
	al := mustCreate(t, w, Object{Kind: KindAirlock, ModuleID: "mod-2"})
	if al.ID != "alk-1" {
		t.Errorf("ID %s", al.ID)
	}
	_, err = w.Create(Object{Kind: KindAirlock, ModuleID: "mod-2"})
	wantCode(t, err, "airlock_exists")

	_, err = w.Create(Object{Kind: KindBerth, ModuleID: "mod-2", Occupant: "juno"})
	wantCode(t, err, "wrong_module_kind")
	_, err = w.Create(Object{Kind: KindBerth, ModuleID: "mod-1", Occupant: "mira"})
	wantCode(t, err, "unknown_occupant")
	b := mustCreate(t, w, Object{Kind: KindBerth, ModuleID: "mod-1", Occupant: "juno"})
	if b.Occupied || b.PowerDraw() != berthDraw {
		t.Errorf("Koje vor der Ankunft: %+v", b)
	}
	_, err = w.Create(Object{Kind: KindBerth, ModuleID: "mod-1", Occupant: "juno"})
	wantCode(t, err, "occupant_has_berth")
	_, err = w.Update(b.ID, Object{ModuleID: "mod-1", Occupant: "oskar"})
	wantCode(t, err, "requires_replacement")
	// Vor der Ankunft darf eine Koje noch weg.
	if err := w.Delete(b.ID); err != nil {
		t.Fatal(err)
	}
}

func TestFerryDocksAndPassengerLeaves(t *testing.T) {
	w := ferryWorld(t)
	mustCreate(t, w, Object{Kind: KindAirlock, ModuleID: "mod-2"})
	for _, n := range []string{"juno", "oskar", "tamsin"} {
		mustCreate(t, w, Object{Kind: KindBerth, ModuleID: "mod-1", Occupant: n})
	}
	if _, err := w.Create(Object{Kind: KindShield, ModuleID: "mod-1", Strength: 10, Model: ModelMk2}); err == nil {
		t.Fatal("Mk2 vor der Fähre")
	}
	if err := w.FerryDock(); err != nil {
		t.Fatal(err)
	}
	for _, b := range w.List(KindBerth) {
		if !b.Occupied {
			t.Errorf("%s nicht eingezogen", b.Occupant)
		}
	}
	// Ilka hatte keine Koje; die kommt jetzt dazu und ist sofort belegt.
	if b := mustCreate(t, w, Object{Kind: KindBerth, ModuleID: "mod-1", Occupant: "ilka"}); !b.Occupied {
		t.Error("Ilka nicht eingezogen")
	}
	wantCode(t, w.Delete("bth-1"), "berth_occupied")
	wantCode(t, w.Delete("alk-1"), "airlock_in_use")

	if err := w.FerryBoard("oskar"); err != nil {
		t.Fatal(err)
	}
	f := w.FerryState()
	if slices.Contains(f.Passengers, "oskar") || !slices.Equal(f.Departed, []string{"oskar"}) {
		t.Errorf("Liste: %+v", f)
	}
	if err := w.Delete("bth-2"); err != nil {
		t.Fatalf("Oskars Koje: %v", err)
	}
	m, err := w.ReadManifest()
	if err != nil || m.Reads != 1 || len(m.Passengers) != 3 {
		t.Errorf("Liste lesen: %+v %v", m, err)
	}
	w.FerryLeaves()
	if _, err := w.ReadManifest(); err == nil {
		t.Error("Liste ohne Fähre")
	}
	if err := w.Delete("alk-1"); err != nil {
		t.Errorf("Schleuse nach dem Ablegen: %v", err)
	}
}

func TestMk2SpinUpAndDraw(t *testing.T) {
	w := ferryWorld(t)
	mustCreate(t, w, Object{Kind: KindAirlock, ModuleID: "mod-2"})
	if err := w.FerryDock(); err != nil {
		t.Fatal(err)
	}
	if ShieldDraw(ModelMk2, 80) != 60 || ShieldDraw(ModelMk1, 80) != 40 {
		t.Fatal("Verbrauch falsch")
	}
	// 150 erzeugt, 40 vergeben: Mk2 mit 80 braucht 60 und passt neben den alten.
	mk2 := mustCreate(t, w, Object{Kind: KindShield, ModuleID: "mod-1", Strength: 80, Model: ModelMk2})
	if mk2.Status != StatusStarting {
		t.Fatalf("Status %s", mk2.Status)
	}
	if s := w.activeShield("mod-1"); s == nil || s.ID != "shd-1" {
		t.Errorf("Während des Anlaufens hält der alte: %v", s)
	}
	w.Advance(spinUp - 1)
	if o, _ := w.Get(mk2.ID); o.Status != StatusStarting {
		t.Errorf("zu früh: %s", o.Status)
	}
	w.Advance(1)
	if o, _ := w.Get(mk2.ID); o.Status != StatusOnline {
		t.Errorf("nach dem Anlaufen: %s", o.Status)
	}
	if d := hitDamage(20, mk2); d != 7 {
		t.Errorf("Mk2 nimmt %d statt 7", d)
	}
}

// Without create_before_destroy the habitat is bare while the Mk2 spins up: the dust finds the gap.
// With it, the old shield goes only once the new one holds: no hit.
func TestDustFindsTheGap(t *testing.T) {
	for _, tc := range []struct {
		name          string
		createFirst   bool
		wantDustHits  int
		wantHabHealth int
	}{
		{"erst abbauen", false, 4, 100 - 4*dustDamage},
		{"erst bauen", true, 0, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := ferryWorld(t)
			mustCreate(t, w, Object{Kind: KindAirlock, ModuleID: "mod-2"})
			mustCreate(t, w, Object{Kind: KindBerth, ModuleID: "mod-1", Occupant: "juno"})
			if err := w.FerryDock(); err != nil {
				t.Fatal(err)
			}
			w.SetDust(true)
			w.Advance(60)
			if w.DustHits() != 0 {
				t.Fatal("Treffer trotz Schild")
			}
			newShield := Object{Kind: KindShield, ModuleID: "mod-1", Strength: 80, Model: ModelMk2}
			if tc.createFirst {
				mustCreate(t, w, newShield)
				w.Advance(spinUp)
				if err := w.Delete("shd-1"); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := w.Delete("shd-1"); err != nil {
					t.Fatal(err)
				}
				mustCreate(t, w, newShield)
				w.Advance(spinUp)
			}
			w.Advance(5 * 60)
			if got := w.DustHits(); got != tc.wantDustHits {
				t.Errorf("Staubtreffer %d, erwartet %d", got, tc.wantDustHits)
			}
			if hab, _ := w.Get("mod-1"); hab.Health != tc.wantHabHealth {
				t.Errorf("Habitat %d %%", hab.Health)
			}
			w.SetDust(false)
		})
	}
}
