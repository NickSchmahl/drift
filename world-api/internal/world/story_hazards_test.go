package world

import (
	"fmt"
	"testing"
	"time"
)

func newStoryWorld(t *testing.T, seed uint64) (*World, *[]LogEntry) {
	t.Helper()
	cfg := DefaultConfig(seed)
	cfg.Hazards = HazardsStory
	w, err := New(cfg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	logs := &[]LogEntry{}
	w.OnUpdate(func(u Update) { *logs = append(*logs, u.Logs...) })
	return w, logs
}

func countType(logs []LogEntry, typ string) int {
	n := 0
	for _, e := range logs {
		if e.Type == typ {
			n++
		}
	}
	return n
}

func TestStoryModeHasNoShowersByDay(t *testing.T) {
	w, logs := newStoryWorld(t, 1)
	w.Advance(24 * 3600)
	if n := countType(*logs, LogHit); n != 0 {
		t.Fatalf("Im Story-Modus kein Schauer am Tag erwartet, %d Einschläge", n)
	}
}

func TestScriptedShowerHitsItsTarget(t *testing.T) {
	w, logs := newStoryWorld(t, 1)
	sh := mustCreate(t, w, Object{Kind: KindShield, Name: "not", ModuleID: "mod-1", Strength: 40, Origin: OriginProvisional})
	err := w.ScheduleShower(600, 300, []ScriptedHit{{After: 10, Damage: 20, Target: "mod-1"}, {After: 200, Damage: 100, Target: "mod-1"}})
	if err != nil {
		t.Fatal(err)
	}
	wantCode(t, w.ScheduleShower(60, 60, []ScriptedHit{{Damage: 1}}), "shower_pending")
	if w.Sim().Warning != nil {
		t.Fatal("Warnung kommt erst mit dem nächsten Schritt der Uhr")
	}
	w.Advance(1)
	if wn := w.Sim().Warning; wn == nil || wn.ExpectedHits != 2 {
		t.Fatalf("Warnung erwartet: %+v", wn)
	}
	w.Advance(620)
	// Provisorium, Stärke 40: 20 × 1,1 × 2 = 44 Schaden.
	if o, _ := w.Get(sh.ID); o == nil || o.Health != 56 {
		t.Fatalf("Notschild nach dem ersten Treffer falsch: %+v", o)
	}
	w.Advance(300)
	if _, err := w.Get(sh.ID); err == nil {
		t.Fatal("Notschild hätte den großen Treffer nicht überleben dürfen")
	}
	if n := countType(*logs, LogShower); n != 2 {
		t.Fatalf("Beginn und Ende des Schauers erwartet, %d Einträge", n)
	}
	// Danach kommt im Story-Modus am Tag nichts mehr.
	w.Advance(12 * 3600)
	if n := countType(*logs, LogHit); n != 2 {
		t.Fatalf("Nur die zwei geplanten Einschläge erwartet, %d", n)
	}
}

func TestHitDamage(t *testing.T) {
	cases := []struct {
		o    Object
		want int
	}{
		{Object{Kind: KindModule, Origin: OriginLegacy}, 30},
		{Object{Kind: KindShield, Strength: 100, Origin: OriginDeclared}, 15},
		{Object{Kind: KindShield, Strength: 50, Origin: OriginDeclared}, 30},
		{Object{Kind: KindShield, Strength: 80, Origin: OriginDeclared}, 21},
		{Object{Kind: KindShield, Strength: 40, Origin: OriginProvisional}, 66},
	}
	for _, c := range cases {
		if got := hitDamage(30, &c.o); got != c.want {
			t.Errorf("hitDamage(30, %+v) = %d, erwartet %d", c.o, got, c.want)
		}
	}
}

func TestNightShowersStartWithSleep(t *testing.T) {
	w, logs := newStoryWorld(t, 1)
	w.Advance(5 * 3600) // ein langer Tag ohne Schauer
	if err := w.Sleep(8); err != nil {
		t.Fatal(err)
	}
	for w.Sim().Sleeping {
		w.Advance(60)
	}
	if countType(*logs, LogHit) == 0 {
		t.Fatal("In der Nacht müssen Schauer kommen")
	}
	first := -1.0
	for _, e := range *logs {
		if e.Type == LogWarning {
			first = e.StationTime
			break
		}
	}
	if want := 5*3600.0 + 10*60; first != want {
		t.Errorf("Erste Warnung zur Zeit %.0f erwartet (20 Minuten nach dem Einschlafen, 10 vorher), war %.0f", want, first)
	}
	if w.Sim().Warning != nil || w.Sim().ShowerActive {
		t.Error("Am Morgen ist kein Schauer mehr unterwegs")
	}
}

// reconcileLike plays the station AI: whenever an object from code is missing, it is built again.
func reconcileLike(t *testing.T, w *World, want Object) {
	t.Helper()
	if !w.Snapshot().Reconcile.Pending {
		return
	}
	_, err := w.Create(want)
	run := ReconcileRun{OK: err == nil, Added: 1}
	if err != nil {
		run = ReconcileRun{Message: err.Error()}
	}
	w.ReportReconcile(run)
}

// The first night of the story must feel like a reward: with a shield from code and the loop on,
// the panel survives and the shield is rebuilt. Checked for many seeds so tuning stays fair.
func TestFirstNightWithReconcileIsSafe(t *testing.T) {
	shield := Object{Kind: KindShield, Name: "habitat", ModuleID: "mod-1", Strength: 80}
	rebuiltTotal := 0
	for seed := uint64(1); seed <= 30; seed++ {
		w, logs := newStoryWorld(t, seed)
		mustCreate(t, w, shield)
		w.UnlockReconcile()
		if _, err := w.SetReconcile(true); err != nil {
			t.Fatal(err)
		}
		if err := w.Sleep(8); err != nil {
			t.Fatal(err)
		}
		for w.Sim().Sleeping {
			w.Advance(2) // the clock holds for the loop, so it rebuilds within a few station seconds
			reconcileLike(t, w, shield)
		}
		var morning LogEntry
		for _, e := range *logs {
			if e.Type == LogMorning {
				morning = e
			}
		}
		if _, err := w.Get("sol-1"); err != nil {
			t.Errorf("Seed %d: Solarpanel verloren. %s", seed, morning.Message)
		}
		rebuiltTotal += morning.Data["rebuilt"].(int)
		if seed == 1 {
			t.Log(morning.Message)
		}
	}
	if rebuiltTotal == 0 {
		t.Error("In 30 Nächten nie neu gebaut: Die Nacht zeigt den Abgleich nicht")
	}
	t.Logf("Neu gebaut in 30 Nächten: %d", rebuiltTotal)
}

func TestClockWaitsForReconcile(t *testing.T) {
	w, _ := newStoryWorld(t, 1)
	sh := mustCreate(t, w, Object{Kind: KindShield, Name: "habitat", ModuleID: "mod-1", Strength: 80})
	_, err := w.SetReconcile(true)
	wantCode(t, err, "reconcile_locked")
	w.UnlockReconcile()
	if _, err := w.SetReconcile(true); err != nil {
		t.Fatal(err)
	}
	w.Heartbeat(RepoStatus{Clean: true, Commits: 2})
	if err = w.ScheduleShower(0, 60, []ScriptedHit{{After: 1, Damage: 1000, Target: "mod-1"}}); err != nil {
		t.Fatal(err)
	}
	w.Advance(5)
	if _, err := w.Get(sh.ID); err == nil {
		t.Fatal("Schild hätte zerstört sein müssen")
	}
	before := w.Sim().StationTime
	w.Tick(1)
	if !w.Sim().ReconcileWait || w.Sim().StationTime != before {
		t.Fatal("Die Uhr muss auf den Abgleich warten")
	}
	for range 10 {
		w.Tick(1)
	}
	if w.Sim().StationTime == before {
		t.Fatal("Nach der Wartezeit muss die Uhr weiterlaufen")
	}
	w.ReportReconcile(ReconcileRun{OK: true, Added: 1})
	if w.Snapshot().Reconcile.Pending {
		t.Fatal("Nach einem erfolgreichen Lauf ist nichts mehr offen")
	}
}

func TestHeartbeatGoesStale(t *testing.T) {
	w, _ := newStoryWorld(t, 1)
	w.Heartbeat(RepoStatus{Clean: false, Commits: 1})
	if r := w.Snapshot().Reconcile; !r.Online || r.Repo.Clean {
		t.Fatalf("Herzschlag nicht übernommen: %+v", r)
	}
	w.lastHeartbeat = time.Now().Add(-time.Minute)
	if w.Snapshot().Reconcile.Online {
		t.Fatal("Ohne Herzschlag ist der Abgleich nicht online")
	}
}

type memStore struct{ resets int }

func (m *memStore) SaveObject(*Object) error      { return nil }
func (m *memStore) DeleteObject(string) error     { return nil }
func (m *memStore) AppendLog(*LogEntry) error     { return nil }
func (m *memStore) SaveMeta(string, []byte) error { return nil }
func (m *memStore) Reset() error                  { m.resets++; return nil }

func TestResetStartsNewGame(t *testing.T) {
	store := &memStore{}
	cfg := DefaultConfig(1)
	cfg.Hazards = HazardsStory
	w, err := New(cfg, store, nil)
	if err != nil {
		t.Fatal(err)
	}
	var resets int
	w.OnUpdate(func(u Update) {
		if u.Reset {
			resets++
		}
	})
	mustCreate(t, w, Object{Kind: KindShield, Name: "x", ModuleID: "mod-1", Strength: 10})
	w.UnlockReconcile()
	if _, err := w.SetReconcile(true); err != nil {
		t.Fatal(err)
	}
	w.Advance(3600)
	if err := w.Reset(); err != nil {
		t.Fatal(err)
	}
	s := w.Snapshot()
	if s.Sim.Game != 1 || s.Sim.StationTime != 0 || len(s.Objects) != 2 || s.Reconcile.Enabled || s.Sim.Hazards != HazardsStory {
		t.Fatalf("Neues Spiel falsch: %+v", s.Sim)
	}
	if store.resets != 1 || resets != 1 {
		t.Fatalf("Speicher und Zuhörer müssen vom Neustart erfahren: %d, %d", store.resets, resets)
	}
	if fmt.Sprintf("%s %s", s.Objects[0].ID, s.Objects[1].ID) != "mod-1 sol-1" {
		t.Fatalf("IDs beginnen wieder bei 1: %s %s", s.Objects[0].ID, s.Objects[1].ID)
	}
}

// Ein Zufallsschauer, den die Sensoren schon melden, darf nach dem Wechsel in den Story-Modus
// nicht hängen bleiben: Sonst ließe sich kein geplanter Schauer mehr ansetzen.
func TestStoryModeCallsOffAnnouncedShower(t *testing.T) {
	cfg := DefaultConfig(1)
	w, err := New(cfg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for range 100000 {
		if w.Sim().Warning != nil {
			break
		}
		w.Advance(10)
	}
	if w.Sim().Warning == nil {
		t.Fatal("Im Zufallsmodus kommt irgendwann eine Warnung")
	}
	if err := w.SetHazards(HazardsStory); err != nil {
		t.Fatal(err)
	}
	if w.Sim().Warning != nil {
		t.Fatal("Nach dem Wechsel ist die Warnung weg")
	}
	if err := w.ScheduleShower(60, 60, []ScriptedHit{{After: 1, Damage: 1, Target: "mod-1"}}); err != nil {
		t.Fatalf("Geplanter Schauer muss gehen: %v", err)
	}
}
