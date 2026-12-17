package world

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func newWorld(t *testing.T, seed uint64) (*World, *[]LogEntry) {
	t.Helper()
	w, err := New(DefaultConfig(seed), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	logs := &[]LogEntry{}
	w.OnUpdate(func(u Update) { *logs = append(*logs, u.Logs...) })
	return w, logs
}

func mustCreate(t *testing.T, w *World, o Object) *Object {
	t.Helper()
	n, err := w.Create(o)
	if err != nil {
		t.Fatalf("Create(%+v): %v", o, err)
	}
	return n
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) || e.Code != code {
		t.Fatalf("Fehler %q erwartet, bekommen: %v", code, err)
	}
}

func TestStartingScenario(t *testing.T) {
	w, _ := newWorld(t, 1)
	s := w.Snapshot()
	if len(s.Objects) != 2 {
		t.Fatalf("2 Objekte erwartet, bekommen %d", len(s.Objects))
	}
	hab, sol := s.Objects[0], s.Objects[1]
	if hab.ID != "mod-1" || hab.ModuleKind != "habitat" || hab.Origin != OriginLegacy {
		t.Errorf("Habitat falsch: %+v", hab)
	}
	if sol.ID != "sol-1" || sol.ModuleID != "mod-1" || sol.Capacity != 50 {
		t.Errorf("Solarpanel falsch: %+v", sol)
	}
	if s.Energy.Production != 50 || s.Energy.Demand != 0 {
		t.Errorf("Energie falsch: %+v", s.Energy)
	}
}

func TestEnergyBudget(t *testing.T) {
	w, _ := newWorld(t, 1)
	sh := mustCreate(t, w, Object{Kind: KindShield, Name: "habitat", ModuleID: "mod-1", Strength: 80})
	if sh.ID != "shd-1" || sh.Status != StatusOnline || sh.Origin != OriginDeclared {
		t.Errorf("Schild falsch: %+v", sh)
	}
	_, err := w.Create(Object{Kind: KindShield, Name: "extra", ModuleID: "mod-1", Strength: 40})
	wantCode(t, err, "energy_budget_exceeded")
	if !strings.Contains(err.Error(), "Benötigt 20, verfügbar 10") {
		t.Errorf("Diagnose ohne Zahlen: %v", err)
	}
	// Ein zweiter Schild mit Stärke 20 braucht 10 und passt genau.
	mustCreate(t, w, Object{Kind: KindShield, Name: "klein", ModuleID: "mod-1", Strength: 20})
	_, err = w.Update(sh.ID, Object{Name: "habitat", ModuleID: "mod-1", Strength: 81})
	wantCode(t, err, "energy_budget_exceeded")
	if _, err := w.Update(sh.ID, Object{Name: "habitat", ModuleID: "mod-1", Strength: 60}); err != nil {
		t.Errorf("Stärke senken muss immer gehen: %v", err)
	}
	if e := w.Snapshot().Energy; e.Demand != 40 || e.Consumption != 40 {
		t.Errorf("Energie nach dem Umbau falsch: %+v", e)
	}
}

func TestPortsAndModules(t *testing.T) {
	w, _ := newWorld(t, 1)
	lab := mustCreate(t, w, Object{Kind: KindModule, Name: "lab", ModuleKind: "lab", ParentID: "mod-1", Port: "east"})
	_, err := w.Create(Object{Kind: KindModule, Name: "dock", ModuleKind: "dock", ParentID: "mod-1", Port: "east"})
	wantCode(t, err, "port_occupied")
	_, err = w.Create(Object{Kind: KindShield, Name: "x", ModuleID: "mod-99", Strength: 10})
	wantCode(t, err, "module_not_found")
	wantCode(t, w.Delete("mod-1"), "module_not_empty")
	_, err = w.Update(lab.ID, Object{Name: "lab", ModuleKind: "lab", ParentID: "mod-1", Port: "west"})
	wantCode(t, err, "requires_replacement")
	if err := w.Delete(lab.ID); err != nil {
		t.Fatal(err)
	}
	_, err = w.Get(lab.ID)
	wantCode(t, err, "not_found")
}

// play runs a fixed script of player actions while time passes in steps of the given size.
func play(t *testing.T, seed uint64, step float64) ([]string, []*Object) {
	w, logs := newWorld(t, seed)
	actions := map[int]func(){
		5 * 60:  func() { mustCreate(t, w, Object{Kind: KindShield, Name: "habitat", ModuleID: "mod-1", Strength: 80}) },
		30 * 60: func() { mustCreate(t, w, Object{Kind: KindSolarArray, Name: "west", ModuleID: "mod-1", Capacity: 40}) },
	}
	elapsed := 0.0
	for elapsed < 6*3600 {
		for at, f := range actions {
			if float64(at) <= elapsed {
				f()
				delete(actions, at)
			}
		}
		w.Advance(step)
		elapsed += step
	}
	var lines []string
	for _, e := range *logs {
		lines = append(lines, fmt.Sprintf("%.0f %s %s", e.StationTime, e.Type, e.Message))
	}
	return lines, w.List("")
}

func TestSeedIsDeterministic(t *testing.T) {
	a, objsA := play(t, 42, 60)
	b, objsB := play(t, 42, 60)
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(objsA, objsB) {
		t.Fatal("gleicher Seed, gleiche Aktionen, aber anderes Ergebnis")
	}
	// Feinere Zeitschritte ändern nichts an Treffern, nur die Aktionen müssen zur gleichen Zeit kommen.
	c, _ := play(t, 42, 30)
	if !reflect.DeepEqual(a, c) {
		t.Fatalf("Ergebnis hängt von der Schrittweite ab:\n%s\n---\n%s", strings.Join(a, "\n"), strings.Join(c, "\n"))
	}
	d, _ := play(t, 43, 60)
	if reflect.DeepEqual(a, d) {
		t.Fatal("anderer Seed, aber gleiches Ergebnis")
	}
	hits := 0
	for _, l := range a {
		if strings.Contains(l, " hit ") {
			hits++
		}
	}
	if hits == 0 {
		t.Fatal("in sechs Stunden kein einziger Einschlag")
	}
}

func TestWarningComesBeforeShower(t *testing.T) {
	w, logs := newWorld(t, 7)
	cfg := DefaultConfig(7)
	w.Advance(cfg.FirstShower - cfg.WarningTime - 1)
	if w.Sim().Warning != nil {
		t.Fatal("Warnung zu früh")
	}
	w.Advance(2)
	warn := w.Sim().Warning
	if warn == nil || warn.Start != cfg.FirstShower || warn.ExpectedHits < cfg.MinHits {
		t.Fatalf("Warnung fehlt oder falsch: %+v", warn)
	}
	w.Advance(cfg.WarningTime)
	if s := w.Sim(); !s.ShowerActive || s.Warning != nil {
		t.Fatalf("Schauer sollte laufen: %+v", s)
	}
	w.Advance(cfg.ShowerDuration)
	if w.Sim().ShowerActive {
		t.Fatal("Schauer nach seinem Ende noch aktiv")
	}
	types := []string{}
	for _, e := range *logs {
		if e.Type == LogWarning || e.Type == LogShower || e.Type == LogHit {
			types = append(types, e.Type)
		}
	}
	if len(types) < 4 || types[0] != LogWarning || types[1] != LogShower || types[len(types)-1] != LogShower {
		t.Fatalf("Reihenfolge falsch: %v", types)
	}
	if w.Sim().Warning != nil {
		t.Fatal("Warnung nach dem Schauer noch aktiv")
	}
}

func TestShieldTakesHitsFirst(t *testing.T) {
	w, logs := newWorld(t, 3)
	mustCreate(t, w, Object{Kind: KindShield, Name: "habitat", ModuleID: "mod-1", Strength: 80})
	cfg := DefaultConfig(3)
	w.Advance(cfg.FirstShower + cfg.ShowerDuration)
	var first *LogEntry
	for i := range *logs {
		if (*logs)[i].Type == LogHit {
			first = &(*logs)[i]
			break
		}
	}
	if first == nil || first.Data["struck"] != "shd-1" {
		t.Fatalf("erster Treffer sollte den Schild treffen: %+v", first)
	}
}

func TestProvisionalDoesNotLast(t *testing.T) {
	w, logs := newWorld(t, 5)
	mustCreate(t, w, Object{Kind: KindShield, Name: "notschild", ModuleID: "mod-1", Strength: 60, Origin: OriginProvisional})
	cfg := DefaultConfig(5)
	w.Advance(cfg.FirstShower + cfg.ShowerDuration)
	if _, err := w.Get("shd-1"); err == nil {
		t.Fatal("Provisorium hat einen Treffer überlebt")
	}

	mustCreate(t, w, Object{Kind: KindSolarArray, Name: "behelf", ModuleID: "mod-1", Capacity: 10, Origin: OriginProvisional})
	if err := w.Sleep(8); err != nil {
		t.Fatal(err)
	}
	for w.Sim().Sleeping {
		w.Tick(0.1)
	}
	for _, o := range w.List("") {
		if o.Origin == OriginProvisional {
			t.Fatalf("Provisorium nach der Nacht noch da: %+v", o)
		}
	}
	last := (*logs)[len(*logs)-1]
	if last.Type != LogMorning || !strings.HasPrefix(last.Message, "Morgenbericht") {
		t.Fatalf("letzter Eintrag sollte der Morgenbericht sein: %+v", last)
	}
	if got := w.Sim().StationTime; got < 8*3600 {
		t.Fatalf("Schlafphase zu kurz: %.0f", got)
	}
}

func TestPausedClockDoesNotMove(t *testing.T) {
	w, _ := newWorld(t, 1)
	w.SetPaused(true)
	w.Tick(10)
	if w.Sim().StationTime != 0 {
		t.Fatal("pausierte Uhr läuft")
	}
	w.SetPaused(false)
	w.Tick(1)
	if w.Sim().StationTime != 30 {
		t.Fatalf("Standardtempo 30 erwartet, Zeit ist %.0f", w.Sim().StationTime)
	}
}

func TestNameDefaultsToIDAndAdopt(t *testing.T) {
	w, _ := newWorld(t, 1)
	sh := mustCreate(t, w, Object{Kind: KindShield, ModuleID: "mod-1", Strength: 10})
	if sh.Name != "shd-1" {
		t.Fatalf("Name sollte die ID sein: %q", sh.Name)
	}
	hab, err := w.Adopt("mod-1")
	if err != nil || hab.Origin != OriginDeclared {
		t.Fatalf("Adopt: %+v %v", hab, err)
	}
	_, err = w.Adopt("mod-9")
	wantCode(t, err, "not_found")
}
