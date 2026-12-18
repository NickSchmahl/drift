package world

import (
	"fmt"
	"time"
)

// The station AI MIRA can run a reconcile loop: it applies the committed code with real `tofu apply`
// in the player's shell container. The world does not run tofu itself; it keeps the switch, learns
// from the loop's heartbeat how the repository looks, and records each run in the logbook.

// Reconcile is the state of the loop as the world knows it.
type Reconcile struct {
	// Unlocked is set by the story once the player knows why the loop exists (always in free play).
	Unlocked bool `json:"unlocked"`
	Enabled  bool `json:"enabled"`
	// Pending is set when an object from code was lost: the code describes more than exists.
	Pending bool `json:"pending"`
	// Online is true while the loop in the shell container sends heartbeats.
	Online  bool          `json:"online"`
	Repo    *RepoStatus   `json:"repo,omitempty"`
	LastRun *ReconcileRun `json:"last_run,omitempty"`
	Runs    int           `json:"runs"`
}

// RepoStatus is what the loop reports about the player's repository (~/station).
type RepoStatus struct {
	// Clean is true when no .tf file has uncommitted changes.
	Clean   bool   `json:"clean"`
	Commits int    `json:"commits"`
	Head    string `json:"head,omitempty"`
}

// ReconcileRun is the result of one loop run.
type ReconcileRun struct {
	StationTime float64 `json:"station_time"`
	OK          bool    `json:"ok"`
	// Skipped names why the loop did not apply, e.g. uncommitted changes.
	Skipped   string `json:"skipped,omitempty"`
	Added     int    `json:"added"`
	Changed   int    `json:"changed"`
	Destroyed int    `json:"destroyed"`
	// Message is the line of tofu output that matters: the summary or the error.
	Message string `json:"message,omitempty"`
}

const (
	// reconcileWait is how long (real seconds) the clock waits for the loop to rebuild what was lost.
	reconcileWait = 8.0
	// heartbeatTimeout is how long the loop counts as online after its last heartbeat.
	heartbeatTimeout = 5 * time.Second
)

// SetReconcile switches the loop on or off. Switching on needs the loop to be unlocked.
func (w *World) SetReconcile(enabled bool) (Reconcile, error) {
	w.lock()
	defer w.unlock()
	if enabled && !w.p.Reconcile.Unlocked {
		return w.reconcileState(), &Error{Code: "reconcile_locked", Status: 409,
			Summary: "Abgleich noch nicht freigegeben",
			Detail:  "MIRA: Den Abgleich übernehme ich, sobald dein Schild als Code im Logbuch steht. Eins nach dem anderen."}
	}
	if w.p.Reconcile.Enabled != enabled {
		w.p.Reconcile.Enabled = enabled
		msg := "MIRA: Abgleich ausgeschaltet. Was verloren geht, bleibt verloren."
		if enabled {
			msg = "MIRA: Abgleich eingeschaltet. Fehlt etwas, das im committeten Code steht, baue ich es nach."
		}
		w.log(LogReconcile, msg, map[string]any{"enabled": enabled})
		w.saveMeta()
	}
	w.pending.State = true
	return w.reconcileState(), nil
}

// UnlockReconcile lets the player switch the loop on.
func (w *World) UnlockReconcile() {
	w.lock()
	defer w.unlock()
	if !w.p.Reconcile.Unlocked {
		w.p.Reconcile.Unlocked = true
		w.pending.State = true
		w.saveMeta()
	}
}

// Heartbeat records the loop's view of the repository and returns what the loop should know.
func (w *World) Heartbeat(repo RepoStatus) (Reconcile, int) {
	w.lock()
	defer w.unlock()
	changed := w.p.Reconcile.Repo == nil || *w.p.Reconcile.Repo != repo || !w.reconcilerOnline()
	w.lastHeartbeat = time.Now()
	w.p.Reconcile.Repo = &repo
	if changed {
		w.pending.State = true
		w.saveMeta()
	}
	return w.reconcileState(), w.p.Game
}

// ReportReconcile records one run of the loop.
func (w *World) ReportReconcile(run ReconcileRun) Reconcile {
	w.lock()
	defer w.unlock()
	r := &w.p.Reconcile
	run.StationTime = w.p.Sim.StationTime
	last := r.LastRun
	r.LastRun, r.Runs = &run, r.Runs+1
	switch {
	case run.Skipped != "":
		if last == nil || last.Skipped != run.Skipped {
			w.log(LogReconcile, "MIRA: Abgleich übersprungen. "+run.Skipped, map[string]any{"skipped": run.Skipped})
		}
	case !run.OK:
		if last == nil || last.Message != run.Message {
			w.log(LogReconcile, "MIRA: Abgleich fehlgeschlagen. "+run.Message, map[string]any{"ok": false, "message": run.Message})
		}
	default:
		r.Pending = false
		w.waited = 0
		if run.Added+run.Changed+run.Destroyed > 0 {
			if w.p.Night != nil {
				w.p.Night.Rebuilt += run.Added
			}
			w.log(LogReconcile, fmt.Sprintf("MIRA hat abgeglichen: %d gebaut, %d geändert, %d abgebaut.", run.Added, run.Changed, run.Destroyed),
				map[string]any{"ok": true, "added": run.Added, "changed": run.Changed, "destroyed": run.Destroyed})
		}
	}
	w.pending.State = true
	w.saveMeta()
	return w.reconcileState()
}

func (w *World) reconcileState() Reconcile {
	r := w.p.Reconcile
	r.Online = w.reconcilerOnline()
	if r.Repo != nil {
		repo := *r.Repo
		r.Repo = &repo
	}
	if r.LastRun != nil {
		run := *r.LastRun
		r.LastRun = &run
	}
	return r
}

func (w *World) reconcilerOnline() bool {
	return !w.lastHeartbeat.IsZero() && time.Since(w.lastHeartbeat) < heartbeatTimeout
}

// waitForReconcile reports whether the clock should hold for the loop: it is on, online and has
// something to rebuild. After reconcileWait real seconds the clock moves on regardless.
func (w *World) waitForReconcile(realSeconds float64) bool {
	r := &w.p.Reconcile
	if !r.Enabled || !r.Pending || !w.reconcilerOnline() {
		w.waited = 0
		return false
	}
	if w.waited >= reconcileWait {
		return false
	}
	w.waited += realSeconds
	w.pending.State = true
	return true
}
