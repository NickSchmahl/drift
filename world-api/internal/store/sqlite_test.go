package store

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/NickSchmahl/drift/world-api/internal/world"
)

func TestWorldSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "drift.db")
	cfg := world.DefaultConfig(11)

	s1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	w1, err := world.New(cfg, s1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w1.Create(world.Object{Kind: world.KindShield, Name: "habitat", ModuleID: "mod-1", Strength: 60}); err != nil {
		t.Fatal(err)
	}
	w1.Advance(cfg.FirstShower + 90)
	before := w1.Snapshot()
	s1.Close()

	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	loaded, err := s2.Load()
	if err != nil {
		t.Fatal(err)
	}
	w2, err := world.New(world.DefaultConfig(999), s2, loaded)
	if err != nil {
		t.Fatal(err)
	}
	after := w2.Snapshot()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("Zustand nach Neustart anders:\nvorher  %+v\nnachher %+v", before, after)
	}
	if after.Sim.Seed != 11 {
		t.Fatalf("Seed muss aus der Datenbank kommen, nicht aus der Konfiguration: %d", after.Sim.Seed)
	}

	// Beide Welten müssen ab hier gleich weiterlaufen.
	w1b, _ := world.New(cfg, nil, nil)
	w1b.Create(world.Object{Kind: world.KindShield, Name: "habitat", ModuleID: "mod-1", Strength: 60})
	w1b.Advance(cfg.FirstShower + 90)
	w1b.Advance(3 * 3600)
	w2.Advance(3 * 3600)
	if !reflect.DeepEqual(w1b.Snapshot(), w2.Snapshot()) {
		t.Fatal("nach dem Neustart läuft die Simulation anders weiter")
	}

	logs, err := s2.Logbook(0, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) < 5 || logs[0].ID != 1 || logs[0].Type != world.LogCreated {
		t.Fatalf("Logbuch unvollständig: %+v", logs)
	}
	more, _ := s2.Logbook(logs[2].ID, 2)
	if len(more) != 2 || more[0].ID != logs[3].ID {
		t.Fatalf("Logbook(after, limit) falsch: %+v", more)
	}
}
