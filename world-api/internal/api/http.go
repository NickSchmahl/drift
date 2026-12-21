// Package api serves the world: HTTP for the provider and tools, WebSocket for the Godot client.
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/NickSchmahl/drift/world-api/internal/story"
	"github.com/NickSchmahl/drift/world-api/internal/world"
)

// Logbook reads stored logbook entries.
type Logbook interface {
	Logbook(after int64, limit int) ([]world.LogEntry, error)
}

// Server wires the world and the story to HTTP.
type Server struct {
	world   *world.World
	story   *story.Engine
	logbook Logbook
	hub     *hub
	// Dev enables routes for tests that steer the world without the story (DRIFT_DEV=1).
	Dev bool
}

// New creates the server and subscribes it to world and story updates.
func New(w *world.World, st *story.Engine, lb Logbook) *Server {
	s := &Server{world: w, story: st, logbook: lb, hub: newHub(w, st)}
	w.OnUpdate(s.hub.publish)
	st.OnChange(s.hub.publishStory)
	return s
}

// Collections map URL paths to object kinds. The names follow the provider resources.
var collections = map[string]world.Kind{
	"modules":      world.KindModule,
	"solar-arrays": world.KindSolarArray,
	"shields":      world.KindShield,
	"airlocks":     world.KindAirlock,
	"berths":       world.KindBerth,
}

// Handler returns the HTTP routes.
func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	m.HandleFunc("GET /v1/station", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.world.Snapshot()) })
	m.HandleFunc("GET /v1/objects", s.listObjects)
	m.HandleFunc("GET /v1/manifest", stationManifest)
	m.HandleFunc("GET /ferry/v1/manifest", s.ferryManifest)
	m.HandleFunc("/ferry/", ferryRefuses)
	if s.Dev {
		m.HandleFunc("POST /v1/dev/ferry", s.devFerry)
	}
	m.HandleFunc("POST /v1/objects/{id}/repair", s.repair)
	m.HandleFunc("POST /v1/objects/{id}/adopt", s.adopt)
	m.HandleFunc("GET /v1/{collection}", s.listCollection)
	m.HandleFunc("POST /v1/{collection}", s.create)
	m.HandleFunc("GET /v1/{collection}/{id}", s.get)
	m.HandleFunc("PUT /v1/{collection}/{id}", s.update)
	m.HandleFunc("DELETE /v1/{collection}/{id}", s.delete)
	m.HandleFunc("GET /v1/sim", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.world.Sim()) })
	m.HandleFunc("POST /v1/sim", s.setSim)
	m.HandleFunc("POST /v1/sim/sleep", s.sleep)
	m.HandleFunc("GET /v1/logbook", s.getLogbook)
	m.HandleFunc("GET /v1/ws", s.hub.serve)
	s.storyRoutes(m)
	return m
}

// objectInput is what clients may set. Everything else belongs to the world.
type objectInput struct {
	Name       string       `json:"name"`
	Origin     world.Origin `json:"origin,omitempty"`
	ModuleKind string       `json:"module_kind,omitempty"`
	ParentID   string       `json:"parent_id,omitempty"`
	Port       string       `json:"port,omitempty"`
	ModuleID   string       `json:"module_id,omitempty"`
	Capacity   int          `json:"capacity,omitempty"`
	Strength   int          `json:"strength,omitempty"`
	Model      string       `json:"model,omitempty"`
	Occupant   string       `json:"occupant,omitempty"`
}

func (in objectInput) object(kind world.Kind) world.Object {
	return world.Object{Kind: kind, Name: in.Name, Origin: in.Origin, ModuleKind: in.ModuleKind,
		ParentID: in.ParentID, Port: in.Port, ModuleID: in.ModuleID, Capacity: in.Capacity, Strength: in.Strength,
		Model: in.Model, Occupant: in.Occupant}
}

func (s *Server) kind(w http.ResponseWriter, r *http.Request) (world.Kind, bool) {
	k, ok := collections[r.PathValue("collection")]
	if !ok {
		writeError(w, &world.Error{Code: "not_found", Status: 404, Summary: "Unbekannter Pfad",
			Detail: "Es gibt modules, solar-arrays, shields, airlocks und berths."})
	}
	return k, ok
}

// getOfKind loads an object and treats an object of another kind as missing.
func (s *Server) getOfKind(w http.ResponseWriter, r *http.Request) (*world.Object, bool) {
	k, ok := s.kind(w, r)
	if !ok {
		return nil, false
	}
	o, err := s.world.Get(r.PathValue("id"))
	if err == nil && o.Kind != k {
		err = &world.Error{Code: "not_found", Status: 404, Summary: "Nicht gefunden", Detail: "Es gibt kein Objekt " + r.PathValue("id") + " dieser Art."}
	}
	if err != nil {
		writeError(w, err)
		return nil, false
	}
	return o, true
}

func (s *Server) listObjects(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.world.List(world.Kind(r.URL.Query().Get("kind"))))
}

func (s *Server) listCollection(w http.ResponseWriter, r *http.Request) {
	if k, ok := s.kind(w, r); ok {
		writeJSON(w, 200, s.world.List(k))
	}
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	k, ok := s.kind(w, r)
	if !ok {
		return
	}
	var in objectInput
	if !readJSON(w, r, &in) {
		return
	}
	o, err := s.world.Create(in.object(k))
	if err != nil {
		s.toolError(w, err)
		return
	}
	writeJSON(w, 201, o)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	if o, ok := s.getOfKind(w, r); ok {
		writeJSON(w, 200, o)
	}
}

func (s *Server) update(w http.ResponseWriter, r *http.Request) {
	o, ok := s.getOfKind(w, r)
	if !ok {
		return
	}
	var in objectInput
	if !readJSON(w, r, &in) {
		return
	}
	n, err := s.world.Update(o.ID, in.object(o.Kind))
	if err != nil {
		s.toolError(w, err)
		return
	}
	writeJSON(w, 200, n)
}

func (s *Server) delete(w http.ResponseWriter, r *http.Request) {
	o, ok := s.getOfKind(w, r)
	if !ok {
		return
	}
	if err := s.world.Delete(o.ID); err != nil {
		s.toolError(w, err)
		return
	}
	w.WriteHeader(204)
}

func (s *Server) repair(w http.ResponseWriter, r *http.Request) {
	o, err := s.world.Repair(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, o)
}

func (s *Server) adopt(w http.ResponseWriter, r *http.Request) {
	o, err := s.world.Adopt(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, o)
}

func (s *Server) setSim(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Speed  *float64 `json:"speed"`
		Paused *bool    `json:"paused"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Speed != nil {
		if err := s.world.SetSpeed(*in.Speed); err != nil {
			writeError(w, err)
			return
		}
	}
	if in.Paused != nil {
		s.world.SetPaused(*in.Paused)
	}
	writeJSON(w, 200, s.world.Sim())
}

func (s *Server) sleep(w http.ResponseWriter, r *http.Request) {
	in := struct {
		Hours float64 `json:"hours"`
	}{Hours: 8}
	if r.ContentLength != 0 && !readJSON(w, r, &in) {
		return
	}
	if err := s.world.Sleep(in.Hours); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, s.world.Sim())
}

func (s *Server) getLogbook(w http.ResponseWriter, r *http.Request) {
	after, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit <= 0 || limit > 1000 {
		limit = 200
	}
	entries, err := s.logbook.Logbook(after, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, entries)
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, &world.Error{Code: "bad_request", Status: 400, Summary: "Anfrage nicht lesbar", Detail: err.Error()})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

// toolError answers with a rule violation and lets the story know, so hints can refer to it.
func (s *Server) toolError(w http.ResponseWriter, err error) {
	var e *world.Error
	if errors.As(err, &e) {
		s.story.ToolError(e.Code)
	}
	writeError(w, err)
}

func writeError(w http.ResponseWriter, err error) {
	var e *world.Error
	if !errors.As(err, &e) {
		e = &world.Error{Code: "internal", Status: 500, Summary: "Interner Fehler", Detail: err.Error()}
	}
	writeJSON(w, e.Status, map[string]any{"error": e})
}

// --- the ferry's on-board system ---

// The ferry has its own endpoint, /ferry. Its system answers one question, the passenger list,
// and takes no orders: nothing is built on the ferry.

// manifest is the ferry's passenger list as its system hands it out.
type manifest struct {
	Passengers []string `json:"passengers"`
	Cargo      []string `json:"cargo"`
	Docked     bool     `json:"docked"`
}

func (s *Server) ferryManifest(w http.ResponseWriter, r *http.Request) {
	f, err := s.world.ReadManifest()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, manifest{Passengers: f.Passengers, Cargo: f.Cargo, Docked: f.Docked})
}

func stationManifest(w http.ResponseWriter, r *http.Request) {
	writeError(w, &world.Error{Code: "not_found", Status: 404, Summary: "Die Station hat keine Passagierliste",
		Detail: "Die Liste steht im Bordsystem der Fähre. Dessen Adresse ist http://world-api:8080/ferry: ein zweiter provider-Block mit alias und diesem endpoint."})
}

func ferryRefuses(w http.ResponseWriter, r *http.Request) {
	writeError(w, &world.Error{Code: "ferry_refuses", Status: 403, Summary: "Die Fähre nimmt keine Aufträge an",
		Detail: "Das Bordsystem der Fähre gibt nur seine Passagierliste heraus (data \"station_manifest\"). Gebaut wird an der Station, mit dem provider ohne alias."})
}

// devFerry steers the ferry for tests: arrive, dock, board (name), leave, dust_on, dust_off.
func (s *Server) devFerry(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Action     string   `json:"action"`
		Name       string   `json:"name"`
		Passengers []string `json:"passengers"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	var err error
	switch in.Action {
	case "arrive":
		s.world.FerryArrives(in.Passengers, []string{"shield_mk2"})
	case "dock":
		err = s.world.FerryDock()
	case "board":
		err = s.world.FerryBoard(in.Name)
	case "leave":
		s.world.FerryLeaves()
	case "dust_on", "dust_off":
		s.world.SetDust(in.Action == "dust_on")
	default:
		err = &world.Error{Code: "invalid", Status: 400, Summary: "Unbekannte Aktion"}
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, map[string]any{"ferry": s.world.FerryState(), "dust_hits": s.world.DustHits()})
}
