package api

import (
	"net/http"

	"github.com/NickSchmahl/drift/world-api/internal/story"
	"github.com/NickSchmahl/drift/world-api/internal/world"
)

// Routes for the campaign, the station AI's reconcile loop and new games.
func (s *Server) storyRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /v1/story", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.story.State()) })
	m.HandleFunc("POST /v1/story/signal", s.signal)
	m.HandleFunc("POST /v1/story/hint", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.story.Hint()) })
	m.HandleFunc("GET /v1/handbook", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.story.Handbook()) })
	m.HandleFunc("POST /v1/shell/commands", s.shellCommand)
	m.HandleFunc("GET /v1/reconcile", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, s.world.Snapshot().Reconcile) })
	m.HandleFunc("POST /v1/reconcile", s.setReconcile)
	m.HandleFunc("POST /v1/reconcile/heartbeat", s.heartbeat)
	m.HandleFunc("POST /v1/reconcile/runs", s.reconcileRun)
	m.HandleFunc("POST /v1/game/new", s.newGame)
}

func (s *Server) signal(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if err := s.story.Signal(in.Name); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(204)
}

// shellCommand takes the command lines the console's shell reports after each prompt.
func (s *Server) shellCommand(w http.ResponseWriter, r *http.Request) {
	var in story.Command
	if !readJSON(w, r, &in) {
		return
	}
	s.story.Command(in)
	w.WriteHeader(204)
}

func (s *Server) setReconcile(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	rec, err := s.world.SetReconcile(in.Enabled)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, 200, rec)
}

// heartbeatReply tells the loop what to do. Game changes when a new game starts.
type heartbeatReply struct {
	world.Reconcile
	Game int `json:"game"`
}

func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request) {
	var in world.RepoStatus
	if !readJSON(w, r, &in) {
		return
	}
	rec, game := s.world.Heartbeat(in)
	writeJSON(w, 200, heartbeatReply{Reconcile: rec, Game: game})
}

func (s *Server) reconcileRun(w http.ResponseWriter, r *http.Request) {
	var in world.ReconcileRun
	if !readJSON(w, r, &in) {
		return
	}
	writeJSON(w, 200, s.world.ReportReconcile(in))
}

func (s *Server) newGame(w http.ResponseWriter, r *http.Request) {
	if err := s.world.Reset(); err != nil {
		writeError(w, err)
		return
	}
	s.story.Sync()
	writeJSON(w, 200, s.world.Snapshot())
}
