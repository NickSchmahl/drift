package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/NickSchmahl/drift/world-api/internal/store"
	"github.com/NickSchmahl/drift/world-api/internal/story"
	"github.com/NickSchmahl/drift/world-api/internal/world"
)

func setup(t *testing.T) (*httptest.Server, *world.World) {
	t.Helper()
	return setupWith(t, world.HazardsRandom)
}

func setupWith(t *testing.T, mode world.HazardMode) (*httptest.Server, *world.World) {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	cfg := world.DefaultConfig(1)
	cfg.Hazards = mode
	w, err := world.New(cfg, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	st, err := story.New(w, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { st.Run(ctx); close(done) }()
	srv := httptest.NewServer(New(w, st, db).Handler())
	t.Cleanup(func() { srv.Close(); cancel(); <-done })
	return srv, w
}

func call(t *testing.T, srv *httptest.Server, method, path, body string, wantStatus int, out any) {
	t.Helper()
	req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s: Status %d erwartet, bekommen %d: %s", method, path, wantStatus, resp.StatusCode, buf.String())
	}
	if out != nil {
		if err := json.Unmarshal(buf.Bytes(), out); err != nil {
			t.Fatalf("%s %s: Antwort nicht lesbar: %v: %s", method, path, err, buf.String())
		}
	}
}

type errorBody struct {
	Error world.Error `json:"error"`
}

func TestObjectLifecycle(t *testing.T) {
	srv, _ := setup(t)

	var sh world.Object
	call(t, srv, "POST", "/v1/shields", `{"name":"habitat","module_id":"mod-1","strength":80}`, 201, &sh)
	if sh.ID != "shd-1" || sh.Kind != world.KindShield || sh.Health != 100 || sh.Status != "online" || sh.Origin != "declared" {
		t.Fatalf("Schild falsch: %+v", sh)
	}

	var e errorBody
	call(t, srv, "POST", "/v1/shields", `{"name":"zwei","module_id":"mod-1","strength":40}`, 409, &e)
	if e.Error.Code != "energy_budget_exceeded" || e.Error.Summary != "Energiebudget überschritten" || e.Error.Detail == "" {
		t.Fatalf("Diagnose falsch: %+v", e)
	}

	call(t, srv, "POST", "/v1/shields", `{"name":"x","module_id":"mod-1","strength":10,"health":5}`, 400, &e)
	if e.Error.Code != "bad_request" || !strings.Contains(e.Error.Detail, "health") {
		t.Fatalf("unbekanntes Feld nicht abgelehnt: %+v", e)
	}

	var got world.Object
	call(t, srv, "GET", "/v1/shields/shd-1", "", 200, &got)
	if got.Strength != 80 {
		t.Fatalf("GET falsch: %+v", got)
	}
	call(t, srv, "GET", "/v1/modules/shd-1", "", 404, &e) // falsche Art zählt als nicht vorhanden
	call(t, srv, "GET", "/v1/robots/1", "", 404, &e)

	call(t, srv, "PUT", "/v1/shields/shd-1", `{"name":"habitat","module_id":"mod-1","strength":50}`, 200, &got)
	if got.Strength != 50 {
		t.Fatalf("PUT falsch: %+v", got)
	}
	call(t, srv, "POST", "/v1/modules", `{"name":"lab","module_kind":"lab","parent_id":"mod-1","port":"east"}`, 201, nil)
	call(t, srv, "PUT", "/v1/shields/shd-1", `{"name":"habitat","module_id":"mod-2","strength":50}`, 400, &e)
	if e.Error.Code != "requires_replacement" {
		t.Fatalf("Ersetzen nicht verlangt: %+v", e)
	}

	call(t, srv, "POST", "/v1/objects/shd-1/repair", "", 200, &got)

	var list []world.Object
	call(t, srv, "GET", "/v1/solar-arrays", "", 200, &list)
	if len(list) != 1 || list[0].ID != "sol-1" {
		t.Fatalf("Liste falsch: %+v", list)
	}

	call(t, srv, "DELETE", "/v1/modules/mod-1", "", 409, &e)
	call(t, srv, "DELETE", "/v1/shields/shd-1", "", 204, nil)
	call(t, srv, "GET", "/v1/shields/shd-1", "", 404, &e)

	var logs []world.LogEntry
	call(t, srv, "GET", "/v1/logbook?after=2", "", 200, &logs)
	if len(logs) == 0 || logs[0].ID != 3 || logs[len(logs)-1].Type != world.LogDeleted {
		t.Fatalf("Logbuch falsch: %+v", logs)
	}
}

func TestSimControls(t *testing.T) {
	srv, w := setup(t)
	var sim world.SimState
	call(t, srv, "POST", "/v1/sim", `{"speed":120,"paused":true}`, 200, &sim)
	if sim.Speed != 120 || !sim.Paused {
		t.Fatalf("Sim falsch: %+v", sim)
	}
	var e errorBody
	call(t, srv, "POST", "/v1/sim", `{"speed":-1}`, 400, &e)
	call(t, srv, "POST", "/v1/sim/sleep", "", 200, &sim)
	if !sim.Sleeping || sim.SleepUntil != 8*3600 {
		t.Fatalf("Schlafphase nicht gestartet: %+v", sim)
	}
	call(t, srv, "POST", "/v1/sim/sleep", `{"hours":2}`, 409, &e)
	for w.Sim().Sleeping {
		w.Tick(1)
	}
	var snap world.Snapshot
	call(t, srv, "GET", "/v1/station", "", 200, &snap)
	if snap.Sim.Sleeping || snap.Sim.StationTime != 8*3600 {
		t.Fatalf("nach dem Aufwachen falsch: %+v", snap.Sim)
	}
}

func TestWebSocketStreamsSnapshotsAndLogs(t *testing.T) {
	srv, _ := setup(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, strings.Replace(srv.URL, "http", "ws", 1)+"/v1/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()

	read := func() message {
		t.Helper()
		_, b, err := conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var m message
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}

	first := read()
	if first.Type != "snapshot" || first.State == nil || len(first.State.Objects) != 2 {
		t.Fatalf("erste Nachricht sollte ein Snapshot sein: %+v", first)
	}
	if second := read(); second.Type != "story" || second.Story == nil || second.Story.Step != "arrival" {
		t.Fatalf("zweite Nachricht sollte die Story sein: %+v", second)
	}

	call(t, srv, "POST", "/v1/shields", `{"name":"habitat","module_id":"mod-1","strength":40}`, 201, nil)
	var gotLog, gotSnap bool
	for !(gotLog && gotSnap) {
		m := read()
		switch m.Type {
		case "log":
			if m.Entry.Type == world.LogCreated && m.Entry.Data["id"] == "shd-1" {
				gotLog = true
			}
		case "snapshot":
			if len(m.State.Objects) == 3 {
				gotSnap = true
			}
		}
	}
}

func TestStoryOverHTTP(t *testing.T) {
	srv, w := setupWith(t, world.HazardsStory)
	var st story.State
	call(t, srv, "GET", "/v1/story", "", 200, &st)
	if st.Step != "arrival" || st.Total < 10 || len(st.Messages) == 0 {
		t.Fatalf("Story-Anfang falsch: %+v", st)
	}
	var e errorBody
	call(t, srv, "POST", "/v1/story/signal", `{"name":"nope"}`, 400, &e)
	call(t, srv, "POST", "/v1/story/signal", `{"name":"device_opened"}`, 204, nil)
	call(t, srv, "POST", "/v1/shell/commands", `{"command":"cat UEBERGABE.md","exit":0,"cwd":"/home/crew/station"}`, 204, nil)
	var hint story.Message
	call(t, srv, "POST", "/v1/story/hint", "", 200, &hint)
	if hint.Kind != "hint" || hint.From != "MIRA" {
		t.Fatalf("Hinweis falsch: %+v", hint)
	}
	call(t, srv, "GET", "/v1/story", "", 200, &st)
	if st.Step != "build_shield" || st.HintsLeft != 2 {
		t.Fatalf("Nach Notiz und Hinweis falsch: %+v", st)
	}

	// Ein Werkzeugfehler wird zum passenden Hinweis.
	call(t, srv, "POST", "/v1/shields", `{"module_id":"mod-1","strength":100,"origin":"provisional"}`, 201, nil)
	call(t, srv, "POST", "/v1/shields", `{"module_id":"mod-1","strength":100}`, 409, &e)
	if e.Error.Code != "energy_budget_exceeded" {
		t.Fatalf("Energiefehler erwartet: %+v", e)
	}
	if w.Sim().Hazards != world.HazardsStory {
		t.Fatal("Story-Modus erwartet")
	}
}

func TestReconcileAndNewGame(t *testing.T) {
	srv, _ := setupWith(t, world.HazardsStory)
	var e errorBody
	call(t, srv, "POST", "/v1/reconcile", `{"enabled":true}`, 409, &e)
	if e.Error.Code != "reconcile_locked" {
		t.Fatalf("Abgleich muss gesperrt sein: %+v", e)
	}
	var hb heartbeatReply
	call(t, srv, "POST", "/v1/reconcile/heartbeat", `{"clean":true,"commits":1,"head":"abc"}`, 200, &hb)
	if !hb.Online || hb.Game != 0 || hb.Repo.Head != "abc" {
		t.Fatalf("Herzschlag-Antwort falsch: %+v", hb)
	}
	var rec world.Reconcile
	call(t, srv, "POST", "/v1/reconcile/runs", `{"ok":true,"added":1}`, 200, &rec)
	if rec.Runs != 1 || rec.LastRun == nil || rec.LastRun.Added != 1 {
		t.Fatalf("Lauf nicht verbucht: %+v", rec)
	}

	var snap world.Snapshot
	call(t, srv, "POST", "/v1/game/new", "", 200, &snap)
	if snap.Sim.Game != 1 || snap.Sim.StationTime != 0 {
		t.Fatalf("Neues Spiel falsch: %+v", snap.Sim)
	}
	var entries []world.LogEntry
	call(t, srv, "GET", "/v1/logbook", "", 200, &entries)
	if len(entries) != 2 {
		t.Fatalf("Neues Logbuch mit zwei Einträgen (Habitat, Panel) erwartet, %d", len(entries))
	}
	call(t, srv, "POST", "/v1/reconcile/heartbeat", `{"clean":true,"commits":1}`, 200, &hb)
	if hb.Game != 1 {
		t.Fatalf("Die Shell muss vom neuen Spiel erfahren: %+v", hb)
	}
}

func TestFerryEndpoint(t *testing.T) {
	srv, w := setup(t)
	call(t, srv, "GET", "/ferry/v1/manifest", "", 503, nil)
	w.FerryArrives([]string{"juno", "oskar"}, []string{"shield_mk2"})
	var m struct {
		Passengers []string `json:"passengers"`
		Docked     bool     `json:"docked"`
	}
	call(t, srv, "GET", "/ferry/v1/manifest", "", 200, &m)
	if len(m.Passengers) != 2 || m.Docked {
		t.Errorf("Liste: %+v", m)
	}
	if f := w.FerryState(); f.Reads != 1 {
		t.Errorf("gelesen: %d", f.Reads)
	}
	call(t, srv, "GET", "/v1/manifest", "", 404, nil)
	call(t, srv, "POST", "/ferry/v1/modules", `{"module_kind":"dock"}`, 403, nil)
	call(t, srv, "POST", "/v1/berths", `{"module_id":"mod-1","occupant":"juno"}`, 201, nil)
	call(t, srv, "POST", "/v1/berths", `{"module_id":"mod-1","occupant":"mira"}`, 400, nil)
}
