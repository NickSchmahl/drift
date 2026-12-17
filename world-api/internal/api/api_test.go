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
	"github.com/NickSchmahl/drift/world-api/internal/world"
)

func setup(t *testing.T) (*httptest.Server, *world.World) {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	w, err := world.New(world.DefaultConfig(1), db, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(w, db).Handler())
	t.Cleanup(srv.Close)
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
