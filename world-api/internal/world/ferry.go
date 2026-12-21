package world

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
)

// The supply ferry of chapter three: a ship with its own on-board system. Its passenger list is
// read through a second endpoint of the world API, the ferry's, never built on. It docks at an
// airlock; its passengers move into berths, and it brings the Mk2 shield.
//
// The dust stream is the hazard of that chapter: while it lasts, every module where people sleep
// takes a hit of dust every half minute it has no shield that holds. Deterministic, without a seed:
// a gap of two minutes always costs the same.

// Ferry is what the station knows about the ferry.
type Ferry struct {
	Passengers []string `json:"passengers"`
	Cargo      []string `json:"cargo"`
	Docked     bool     `json:"docked"`
	// Departed are passengers who went back on board for the return flight.
	Departed []string `json:"departed,omitempty"`
	// Reads counts how often the passenger list was read through the ferry's endpoint.
	Reads int `json:"reads"`
}

// dustState is the dust stream while it lasts.
type dustState struct {
	// Next is when the next dust hit lands on a bare module where people sleep, by module ID.
	Next map[string]float64 `json:"next"`
}

const (
	dustDelay    = 15.0 // seconds from a module going bare to the first hit
	dustInterval = 30.0
	dustDamage   = 6
)

// FerryArrives starts the ferry's approach: radio contact, a passenger list to read.
func (w *World) FerryArrives(passengers, cargo []string) {
	w.lock()
	defer w.unlock()
	w.p.Ferry = &Ferry{Passengers: slices.Clone(passengers), Cargo: slices.Clone(cargo)}
	w.log(LogFerry, fmt.Sprintf("Funkkontakt mit der Versorgungsfähre. An Bord: %s.", strings.Join(passengers, ", ")),
		map[string]any{"phase": "contact", "passengers": passengers})
	w.pending.State = true
	w.saveMeta()
}

// FerryState returns a copy of the ferry state, or nil when no ferry is around.
func (w *World) FerryState() *Ferry {
	w.lock()
	defer w.unlock()
	return w.ferryCopy()
}

func (w *World) ferryCopy() *Ferry {
	if w.p.Ferry == nil {
		return nil
	}
	f := *w.p.Ferry
	f.Passengers, f.Cargo, f.Departed = slices.Clone(f.Passengers), slices.Clone(f.Cargo), slices.Clone(f.Departed)
	return &f
}

// ReadManifest is the ferry's on-board system answering: its passenger list. It counts the read.
func (w *World) ReadManifest() (*Ferry, error) {
	w.lock()
	defer w.unlock()
	if w.p.Ferry == nil {
		return nil, &Error{Code: "no_ferry", Status: 503, Summary: "Funkstille",
			Detail: "Keine Fähre in Reichweite. Ihr Bordsystem antwortet erst, wenn sie im Anflug ist."}
	}
	w.p.Ferry.Reads++
	w.pending.State = true
	w.saveMeta()
	return w.ferryCopy(), nil
}

// FerryDock docks the ferry at a declared airlock. Passengers with a berth move in.
func (w *World) FerryDock() error {
	w.lock()
	defer w.unlock()
	f := w.p.Ferry
	if f == nil {
		return &Error{Code: "no_ferry", Status: 409, Summary: "Keine Fähre in Reichweite"}
	}
	if f.Docked {
		return nil
	}
	if w.airlock() == nil {
		return &Error{Code: "no_airlock", Status: 409, Summary: "Keine Schleuse",
			Detail: "Die Fähre dockt nur an einer Schleuse an einem Dock-Modul an."}
	}
	f.Docked = true
	w.p.Mk2 = slices.Contains(f.Cargo, "shield_mk2") || w.p.Mk2
	var housed, waiting []string
	for _, name := range f.Passengers {
		if b := w.berthOf(name); b != nil {
			b.Occupied = true
			w.saveObject(b)
			housed = append(housed, name)
		} else {
			waiting = append(waiting, name)
		}
	}
	msg := "Die Fähre hat angedockt."
	if len(housed) > 0 {
		msg += " In ihre Kojen ziehen: " + strings.Join(housed, ", ") + "."
	}
	if len(waiting) > 0 {
		msg += " Ohne Koje, schläft vorerst an Bord der Fähre: " + strings.Join(waiting, ", ") + "."
	}
	w.recompute()
	w.log(LogFerry, msg, map[string]any{"phase": "docked", "housed": housed, "waiting": waiting})
	w.saveMeta()
	return nil
}

// FerryBoard sends a passenger back on board for the return flight: off the list, out of the berth.
// The berth stays until someone removes it.
func (w *World) FerryBoard(name string) error {
	w.lock()
	defer w.unlock()
	f := w.p.Ferry
	if f == nil || !slices.Contains(f.Passengers, name) {
		return &Error{Code: "not_aboard", Status: 409, Summary: "Nicht auf der Liste"}
	}
	f.Passengers = slices.DeleteFunc(f.Passengers, func(s string) bool { return s == name })
	f.Departed = append(f.Departed, name)
	if b := w.berthOf(name); b != nil {
		b.Occupied = false
		w.saveObject(b)
	}
	w.recompute()
	w.log(LogFerry, fmt.Sprintf("%s geht zurück an Bord der Fähre und fliegt mit ihr zurück. Die Passagierliste ist jetzt kürzer.", title(name)),
		map[string]any{"phase": "boarded", "name": name})
	w.saveMeta()
	return nil
}

// FerryLeaves undocks the ferry. What it brought stays.
func (w *World) FerryLeaves() {
	w.lock()
	defer w.unlock()
	if w.p.Ferry == nil {
		return
	}
	w.p.Ferry = nil
	w.log(LogFerry, "Die Fähre legt ab.", map[string]any{"phase": "left"})
	w.pending.State = true
	w.saveMeta()
}

// SetDust starts or ends the dust stream.
func (w *World) SetDust(on bool) {
	w.lock()
	defer w.unlock()
	if on == (w.p.Dust != nil) {
		return
	}
	if on {
		w.p.Dust = &dustState{Next: map[string]float64{}}
		w.p.DustHits = 0
		w.log(LogDust, "Die Station treibt in einen Staubstrom. Wo kein Schild hält, prasselt es.", map[string]any{"phase": "start"})
		w.trackDust()
	} else {
		w.p.Dust = nil
		w.log(LogDust, "Der Staubstrom liegt hinter uns.", map[string]any{"phase": "end"})
	}
	w.pending.State = true
	w.saveMeta()
}

// DustHits counts the dust hits on bare modules since the stream began.
func (w *World) DustHits() int {
	w.lock()
	defer w.unlock()
	return w.p.DustHits
}

// trackDust updates when bare modules where people sleep get hit next. Called after every change.
func (w *World) trackDust() {
	d := w.p.Dust
	if d == nil {
		return
	}
	bare := map[string]bool{}
	for _, o := range w.objects {
		if o.Kind == KindBerth && o.Occupied && w.activeShield(o.ModuleID) == nil {
			if _, ok := w.objects[o.ModuleID]; ok {
				bare[o.ModuleID] = true
			}
		}
	}
	for id := range d.Next {
		if !bare[id] {
			delete(d.Next, id)
		}
	}
	for id := range bare {
		if _, ok := d.Next[id]; !ok {
			d.Next[id] = w.p.Sim.StationTime + dustDelay
		}
	}
}

// nextDust returns the next dust hit: when and on which module.
func (w *World) nextDust() (float64, string) {
	at, target := math.Inf(1), ""
	if w.p.Dust == nil {
		return at, target
	}
	ids := make([]string, 0, len(w.p.Dust.Next))
	for id := range w.p.Dust.Next {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if t := w.p.Dust.Next[id]; t < at {
			at, target = t, id
		}
	}
	return at, target
}

func (w *World) landDust(id string) {
	w.p.Dust.Next[id] += dustInterval
	m, ok := w.objects[id]
	if !ok {
		return
	}
	w.p.DustHits++
	m.Health = max(m.Health-dustDamage, 10)
	w.saveObject(m)
	w.recompute()
	w.log(LogHit, fmt.Sprintf("Staub prasselt auf Modul „%s“, kein Schild hält ihn auf. Noch %d %%.", m.Name, m.Health),
		map[string]any{"target": id, "struck": id, "damage": dustDamage, "health": m.Health, "dust": true})
}

// nextSpinUp returns when the next Mk2 shield finishes spinning up.
func (w *World) nextSpinUp() float64 {
	at := math.Inf(1)
	for _, o := range w.objects {
		if o.Status == StatusStarting {
			at = min(at, o.CreatedAt+spinUp)
		}
	}
	return at
}

// airlock returns a declared airlock on a dock, or nil.
func (w *World) airlock() *Object {
	for _, o := range w.objects {
		if o.Kind == KindAirlock && o.Origin == OriginDeclared {
			return o
		}
	}
	return nil
}

func (w *World) berthOf(name string) *Object {
	for _, o := range w.objects {
		if o.Kind == KindBerth && o.Occupant == name {
			return o
		}
	}
	return nil
}

func title(name string) string {
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}
