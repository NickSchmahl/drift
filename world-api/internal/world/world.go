package world

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Store persists the world. Writes happen while the world is locked, in the order of changes.
type Store interface {
	SaveObject(o *Object) error
	DeleteObject(id string) error
	AppendLog(e *LogEntry) error // sets e.ID
	SaveMeta(key string, value []byte) error
	// Reset deletes everything: objects, logbook and meta data.
	Reset() error
}

// Loaded is what a store hands back on start.
type Loaded struct {
	Objects []*Object
	Meta    map[string][]byte
}

// Update tells listeners what changed.
type Update struct {
	Logs  []LogEntry
	State bool
	// Reset is set when a new game started; listeners drop what they know about the old one.
	Reset bool
}

// World is the station. All methods are safe for concurrent use.
type World struct {
	mu        sync.Mutex
	cfg       Config
	store     Store
	objects   map[string]*Object
	listeners []func(Update)
	pending   Update

	p persisted
	// lastSaved is the station time of the last meta save.
	lastSaved float64
	shower    shower
	// lastHeartbeat is when the reconcile loop last checked in (real time, not persisted).
	lastHeartbeat time.Time
	// waited is how long (real seconds) the clock has been holding for the reconcile loop.
	waited float64
}

// persisted is the simulation state that is not in the objects. It is stored as one JSON value.
type persisted struct {
	Sim      SimState     `json:"sim"`
	Counters map[Kind]int `json:"counters"`
	// Game counts new games; the shell container resets the player's files when it changes.
	Game    int        `json:"game"`
	Hazards HazardMode `json:"hazards,omitempty"`
	// HazardBase is where the seeded chain of showers starts; Shower indexes into it.
	HazardBase float64     `json:"hazard_base"`
	Shower     int         `json:"shower"`
	Scripted   *shower     `json:"scripted,omitempty"`
	HitIndex   int         `json:"hit_index"`
	Warned     bool        `json:"warned"`
	Started    bool        `json:"started"`
	Night      *nightStats `json:"night,omitempty"`
	Reconcile  Reconcile   `json:"reconcile"`
	Ferry      *Ferry      `json:"ferry,omitempty"`
	Dust       *dustState  `json:"dust,omitempty"`
	DustHits   int         `json:"dust_hits,omitempty"`
	// Mk2 is true once the ferry brought the Mk2 shield.
	Mk2 bool `json:"mk2,omitempty"`
}

type nightStats struct {
	Start     float64  `json:"start"`
	Hits      int      `json:"hits"`
	Absorbed  int      `json:"absorbed"`
	Destroyed []string `json:"destroyed"`
	// Rebuilt counts objects the reconcile loop built again during the night.
	Rebuilt int `json:"rebuilt"`
}

const metaKey = "state"

// New creates a world. With loaded == nil or without saved state, the starting scenario is set up.
func New(cfg Config, store Store, loaded *Loaded) (*World, error) {
	w := &World{cfg: cfg, store: store, objects: map[string]*Object{}}
	if loaded != nil && loaded.Meta[metaKey] != nil {
		if err := json.Unmarshal(loaded.Meta[metaKey], &w.p); err != nil {
			return nil, fmt.Errorf("gespeicherten Zustand lesen: %w", err)
		}
		w.cfg.Seed = w.p.Sim.Seed
		if w.p.Hazards == "" { // saved before the story existed
			w.p.Hazards = HazardsRandom
			w.p.Reconcile.Unlocked = true
		}
		for _, o := range loaded.Objects {
			if o.Kind == KindShield && o.Model == "" { // saved before Mk2 existed
				o.Model = ModelMk1
			}
			w.objects[o.ID] = o
		}
		w.shower = showerAt(w.cfg, w.p.Shower, w.p.HazardBase)
		w.lastSaved = w.p.Sim.StationTime
		w.recompute()
		w.pending = Update{}
		return w, nil
	}
	w.init()
	if err := w.setupScenario(); err != nil {
		return nil, err
	}
	w.saveMeta()
	w.pending = Update{}
	return w, nil
}

// setupScenario builds the station the previous crew left behind: one habitat and one solar array.
func (w *World) setupScenario() error {
	hab, err := w.create(Object{Kind: KindModule, Name: "habitat", ModuleKind: "habitat", Origin: OriginLegacy})
	if err != nil {
		return err
	}
	_, err = w.create(Object{Kind: KindSolarArray, Name: "east", ModuleID: hab.ID, Capacity: 50, Origin: OriginLegacy})
	return err
}

// OnUpdate registers a listener. It is called after each change, outside the lock.
func (w *World) OnUpdate(f func(Update)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.listeners = append(w.listeners, f)
}

func (w *World) lock() { w.mu.Lock() }

// unlock releases the lock and tells listeners about what changed meanwhile.
func (w *World) unlock() {
	u := w.pending
	w.pending = Update{}
	ls := slices.Clone(w.listeners)
	w.mu.Unlock()
	if !u.State && len(u.Logs) == 0 {
		return
	}
	for _, f := range ls {
		f(u)
	}
}

// --- reading ---

// Snapshot returns a copy of the whole visible state.
func (w *World) Snapshot() Snapshot {
	w.lock()
	defer w.unlock()
	return Snapshot{Sim: w.simState(), Energy: w.energy(), Objects: w.list(""), Reconcile: w.reconcileState(),
		Ferry: w.ferryCopy(), Dust: w.p.Dust != nil}
}

// List returns copies of all objects of a kind ("" for all), sorted by ID.
func (w *World) List(kind Kind) []*Object {
	w.lock()
	defer w.unlock()
	return w.list(kind)
}

func (w *World) list(kind Kind) []*Object {
	out := []*Object{}
	for _, id := range slices.Sorted(maps.Keys(w.objects)) {
		o := w.objects[id]
		if kind == "" || o.Kind == kind {
			c := *o
			out = append(out, &c)
		}
	}
	return out
}

// Get returns a copy of one object.
func (w *World) Get(id string) (*Object, error) {
	w.lock()
	defer w.unlock()
	o, ok := w.objects[id]
	if !ok {
		return nil, errNotFound(id)
	}
	c := *o
	return &c, nil
}

// Sim returns the clock state.
func (w *World) Sim() SimState {
	w.lock()
	defer w.unlock()
	return w.simState()
}

func (w *World) simState() SimState {
	s := w.p.Sim
	if sh := w.activeShower(); sh != nil && w.p.Warned && !w.p.Started {
		s.Warning = &Warning{Start: sh.Start, ExpectedHits: len(sh.Hits)}
	}
	s.ShowerActive = w.p.Started
	s.Game, s.Hazards = w.p.Game, w.p.Hazards
	r := w.p.Reconcile
	s.ReconcileWait = r.Enabled && r.Pending && w.reconcilerOnline() && w.waited < reconcileWait
	return s
}

// --- changing objects ---

// Create adds an object. ID, health, status and creation time are set by the world.
func (w *World) Create(o Object) (*Object, error) {
	w.lock()
	defer w.unlock()
	n, err := w.create(o)
	if err != nil {
		return nil, err
	}
	c := *n
	return &c, nil
}

func (w *World) create(o Object) (*Object, error) {
	if o.Origin == "" {
		o.Origin = OriginDeclared
	}
	if err := w.validate(&o, nil); err != nil {
		return nil, err
	}
	if err := w.checkEnergy(&o, o.PowerDraw(), ""); err != nil {
		return nil, err
	}
	if o.Kind == KindBerth && w.p.Ferry != nil && w.p.Ferry.Docked {
		o.Occupied = true // the passenger is already aboard the station
	}
	w.p.Counters[o.Kind]++
	o.ID = fmt.Sprintf("%s-%d", idPrefix[o.Kind], w.p.Counters[o.Kind])
	if o.Name == "" {
		o.Name = o.ID
	}
	o.Health = 100
	o.CreatedAt = w.p.Sim.StationTime
	n := &o
	w.objects[n.ID] = n
	w.saveObject(n)
	w.recompute()
	w.log(LogCreated, fmt.Sprintf("%s „%s“ gebaut (%s).", label(n), n.Name, originLabel[n.Origin]), map[string]any{"id": n.ID, "origin": n.Origin})
	w.saveMeta()
	return n, nil
}

// Update changes the attributes that can change in place: name, capacity, strength.
// Everything else needs a replacement; the provider plans that as destroy and create.
func (w *World) Update(id string, desired Object) (*Object, error) {
	w.lock()
	defer w.unlock()
	o, ok := w.objects[id]
	if !ok {
		return nil, errNotFound(id)
	}
	desired.Kind = o.Kind
	desired.Origin = o.Origin
	if desired.Model == "" {
		desired.Model = o.Model
	}
	if desired.Name == "" {
		desired.Name = o.ID
	}
	if err := w.validate(&desired, o); err != nil {
		return nil, err
	}
	if desired.ModuleKind != o.ModuleKind || desired.ParentID != o.ParentID || desired.Port != o.Port || desired.ModuleID != o.ModuleID ||
		desired.Model != o.Model || desired.Occupant != o.Occupant {
		return nil, &Error{Code: "requires_replacement", Status: 400,
			Summary: "Änderung nur durch Neubau möglich",
			Detail:  "module_kind, parent_id, port, module_id, model und occupant lassen sich nicht im laufenden Betrieb ändern."}
	}
	if desired.PowerDraw() > o.PowerDraw() {
		if err := w.checkEnergy(&desired, desired.PowerDraw(), o.ID); err != nil {
			return nil, err
		}
	}
	o.Name, o.Capacity, o.Strength = desired.Name, desired.Capacity, desired.Strength
	w.saveObject(o)
	w.recompute()
	w.log(LogUpdated, fmt.Sprintf("%s „%s“ umgebaut.", label(o), o.Name), map[string]any{"id": o.ID})
	c := *o
	return &c, nil
}

// Delete removes an object. Modules must be empty.
func (w *World) Delete(id string) error {
	w.lock()
	defer w.unlock()
	o, ok := w.objects[id]
	if !ok {
		return errNotFound(id)
	}
	switch {
	case o.Kind == KindBerth && o.Occupied:
		return &Error{Code: "berth_occupied", Status: 409,
			Summary: "Koje belegt",
			Detail:  fmt.Sprintf("In Koje %s „%s“ schläft %s. Eine belegte Koje wird nicht abgerissen.", o.ID, o.Name, title(o.Occupant))}
	case o.Kind == KindAirlock && w.p.Ferry != nil && w.p.Ferry.Docked:
		return &Error{Code: "airlock_in_use", Status: 409,
			Summary: "Schleuse in Betrieb",
			Detail:  fmt.Sprintf("An Schleuse %s hängt die Fähre.", o.ID)}
	}
	if o.Kind == KindModule {
		var attached []string
		for _, x := range w.objects {
			if x.ModuleID == id || x.ParentID == id {
				attached = append(attached, x.ID)
			}
		}
		if len(attached) > 0 {
			sort.Strings(attached)
			return &Error{Code: "module_not_empty", Status: 409,
				Summary: "Modul nicht leer",
				Detail:  fmt.Sprintf("Am Modul %s hängen noch: %v. Erst diese abbauen.", id, attached)}
		}
	}
	w.remove(o)
	w.recompute()
	w.log(LogDeleted, fmt.Sprintf("%s „%s“ abgebaut.", label(o), o.Name), map[string]any{"id": o.ID})
	return nil
}

// Adopt marks an object as declared: it is now managed in code (tofu import).
// Objects of the previous crew and provisional ones become permanent this way.
func (w *World) Adopt(id string) (*Object, error) {
	w.lock()
	defer w.unlock()
	o, ok := w.objects[id]
	if !ok {
		return nil, errNotFound(id)
	}
	if o.Origin != OriginDeclared {
		before := o.Origin
		o.Origin = OriginDeclared
		w.saveObject(o)
		w.recompute()
		w.log(LogAdopted, fmt.Sprintf("%s „%s“ in Code übernommen (vorher: %s).", label(o), o.Name, originLabel[before]),
			map[string]any{"id": o.ID, "before": before})
	}
	c := *o
	return &c, nil
}

// Repair patches an object by hand back to full health.
func (w *World) Repair(id string) (*Object, error) {
	w.lock()
	defer w.unlock()
	o, ok := w.objects[id]
	if !ok {
		return nil, errNotFound(id)
	}
	o.Health = 100
	w.saveObject(o)
	w.recompute()
	w.log(LogRepaired, fmt.Sprintf("%s „%s“ von Hand geflickt.", label(o), o.Name), map[string]any{"id": o.ID})
	c := *o
	return &c, nil
}

func (w *World) remove(o *Object) {
	delete(w.objects, o.ID)
	if w.store != nil {
		w.check(w.store.DeleteObject(o.ID))
	}
}

// --- validation and energy ---

var idPrefix = map[Kind]string{KindModule: "mod", KindSolarArray: "sol", KindShield: "shd", KindAirlock: "alk", KindBerth: "bth"}

func (w *World) validate(o *Object, existing *Object) error {
	if !o.Origin.valid() {
		return invalid("origin", "muss declared, provisional oder legacy sein")
	}
	if len(o.Name) > 64 {
		return invalid("name", "höchstens 64 Zeichen")
	}
	switch o.Kind {
	case KindModule:
		if !moduleKinds[o.ModuleKind] {
			return invalid("module_kind", "muss habitat, lab, dock, storage oder datacenter sein")
		}
		if (o.ParentID == "") != (o.Port == "") {
			return invalid("parent_id", "parent_id und port gehören zusammen")
		}
		if o.ParentID != "" {
			if !ports[o.Port] {
				return invalid("port", "muss north, east, south oder west sein")
			}
			if err := w.requireModule("parent_id", o.ParentID); err != nil {
				return err
			}
			if existing == nil {
				for _, x := range w.objects {
					if x.Kind == KindModule && x.ParentID == o.ParentID && x.Port == o.Port {
						return &Error{Code: "port_occupied", Status: 409, Field: "port",
							Summary: "Andockpunkt belegt",
							Detail:  fmt.Sprintf("Am Andockpunkt %s von %s hängt schon %s.", o.Port, o.ParentID, x.ID)}
					}
				}
			}
		}
	case KindSolarArray:
		if err := w.requireModule("module_id", o.ModuleID); err != nil {
			return err
		}
		if o.Capacity < 1 || o.Capacity > 100 {
			return invalid("capacity", "muss zwischen 1 und 100 liegen")
		}
	case KindShield:
		if err := w.requireModule("module_id", o.ModuleID); err != nil {
			return err
		}
		if o.Strength < 1 || o.Strength > 100 {
			return invalid("strength", "muss zwischen 1 und 100 liegen")
		}
		if o.Model == "" {
			o.Model = ModelMk1
		}
		if !shieldModels[o.Model] {
			return invalid("model", "muss mk1 oder mk2 sein")
		}
		if existing == nil && o.Model == ModelMk2 && !w.p.Mk2 {
			return &Error{Code: "model_unavailable", Status: 409, Field: "model",
				Summary: "Kein Mk2 an Bord",
				Detail:  "Mk2-Schilde gibt es erst, wenn die Fähre sie gebracht hat."}
		}
	case KindAirlock:
		if err := w.requireModuleKind("module_id", o.ModuleID, "dock"); err != nil {
			return err
		}
		if existing == nil {
			for _, x := range w.objects {
				if x.Kind == KindAirlock && x.ModuleID == o.ModuleID {
					return &Error{Code: "airlock_exists", Status: 409, Field: "module_id",
						Summary: "Dock hat schon eine Schleuse",
						Detail:  fmt.Sprintf("Am Dock %s ist schon die Schleuse %s.", o.ModuleID, x.ID)}
				}
			}
		}
	case KindBerth:
		if err := w.requireModuleKind("module_id", o.ModuleID, "habitat"); err != nil {
			return err
		}
		if err := w.validOccupant(o, existing); err != nil {
			return err
		}
	default:
		return invalid("kind", "unbekannte Art")
	}
	return nil
}

func (w *World) requireModule(field, id string) error {
	if id == "" {
		return invalid(field, "fehlt")
	}
	m, ok := w.objects[id]
	if !ok || m.Kind != KindModule {
		return &Error{Code: "module_not_found", Status: 400, Field: field, Summary: "Modul nicht gefunden",
			Detail: fmt.Sprintf("Es gibt kein Modul %s.", id)}
	}
	return nil
}

// requireModuleKind is requireModule for a certain module kind.
func (w *World) requireModuleKind(field, id, kind string) error {
	if err := w.requireModule(field, id); err != nil {
		return err
	}
	if m := w.objects[id]; m.ModuleKind != kind {
		return &Error{Code: "wrong_module_kind", Status: 400, Field: field, Summary: "Falsches Modul",
			Detail: fmt.Sprintf("%s ist ein Modul der Art %s, gebraucht wird %s.", id, m.ModuleKind, kind)}
	}
	return nil
}

// validOccupant checks a berth's occupant: someone on the ferry's passenger list, one berth each.
func (w *World) validOccupant(o, existing *Object) error {
	if o.Occupant == "" {
		return invalid("occupant", "fehlt: wer soll hier schlafen?")
	}
	if existing != nil {
		return nil // the occupant cannot change, Update checks that
	}
	f := w.p.Ferry
	if f == nil || !slices.Contains(f.Passengers, o.Occupant) {
		list := "Es ist keine Fähre in Reichweite."
		if f != nil {
			list = "Auf der Passagierliste stehen: " + strings.Join(f.Passengers, ", ") + "."
		}
		return &Error{Code: "unknown_occupant", Status: 400, Field: "occupant", Summary: "Niemand dieses Namens",
			Detail: fmt.Sprintf("%q kommt nicht an Bord. %s", o.Occupant, list)}
	}
	if b := w.berthOf(o.Occupant); b != nil {
		return &Error{Code: "occupant_has_berth", Status: 409, Field: "occupant", Summary: "Hat schon eine Koje",
			Detail: fmt.Sprintf("%s schläft schon in Koje %s „%s“.", title(o.Occupant), b.ID, b.Name)}
	}
	return nil
}

// checkEnergy checks that the budget covers extra more draw for o, leaving out the object exclude
// (the one being changed).
func (w *World) checkEnergy(o *Object, extra int, exclude string) error {
	if extra <= 0 {
		return nil
	}
	prod, demand := 0, 0
	for _, o := range w.objects {
		prod += o.PowerOutput()
		if o.ID != exclude {
			demand += o.PowerDraw()
		}
	}
	if demand+extra > prod {
		field, advice := "strength", "Mehr Solarpanels bauen oder die Stärke senken."
		if o.Kind != KindShield {
			field, advice = "", "Mehr Solarpanels bauen."
		}
		return &Error{Code: "energy_budget_exceeded", Status: 409, Field: field,
			Summary: "Energiebudget überschritten",
			Detail: fmt.Sprintf("Benötigt %d, verfügbar %d (Erzeugung %d, schon vergeben %d). %s",
				extra, prod-demand, prod, demand, advice)}
	}
	return nil
}

func (w *World) energy() Energy {
	var e Energy
	for _, o := range w.objects {
		e.Production += o.PowerOutput()
		e.Demand += o.PowerDraw()
		if o.Status != StatusUnpowered {
			e.Consumption += o.PowerDraw()
		}
	}
	return e
}

// recompute derives every status. Shields get power in the order they were built.
func (w *World) recompute() {
	budget := 0
	for _, o := range w.objects {
		budget += o.PowerOutput()
	}
	objs := slices.Collect(maps.Values(w.objects))
	sort.Slice(objs, func(i, j int) bool {
		if objs[i].CreatedAt != objs[j].CreatedAt {
			return objs[i].CreatedAt < objs[j].CreatedAt
		}
		return objs[i].ID < objs[j].ID
	})
	for _, o := range objs {
		status := StatusOnline
		if o.Health < 100 {
			status = StatusDamaged
		}
		if d := o.PowerDraw(); d > 0 {
			if d > budget {
				status = StatusUnpowered
			} else {
				budget -= d
				if o.Kind == KindShield && o.Model == ModelMk2 && w.p.Sim.StationTime < o.CreatedAt+spinUp {
					status = StatusStarting
				}
			}
		}
		o.Status = status
	}
	w.trackDust()
	w.pending.State = true
}

// --- logbook and persistence ---

func (w *World) log(typ, msg string, data map[string]any) {
	e := LogEntry{StationTime: w.p.Sim.StationTime, Type: typ, Message: msg, Data: data}
	if w.store != nil {
		w.check(w.store.AppendLog(&e))
	}
	w.pending.Logs = append(w.pending.Logs, e)
}

func (w *World) saveObject(o *Object) {
	if w.store != nil {
		w.check(w.store.SaveObject(o))
	}
}

func (w *World) saveMeta() {
	w.lastSaved = w.p.Sim.StationTime
	if w.store == nil {
		return
	}
	b, err := json.Marshal(w.p)
	w.check(err)
	w.check(w.store.SaveMeta(metaKey, b))
}

// check panics on storage errors: a world that cannot persist must not keep running silently.
func (w *World) check(err error) {
	if err != nil {
		panic(fmt.Sprintf("Speichern fehlgeschlagen: %v", err))
	}
}

var originLabel = map[Origin]string{
	OriginDeclared:    "aus Code",
	OriginProvisional: "Provisorium, von Hand",
	OriginLegacy:      "Bestand der Vorgängercrew",
}

func label(o *Object) string {
	switch o.Kind {
	case KindModule:
		return "Modul"
	case KindSolarArray:
		return "Solarpanel"
	case KindShield:
		return "Schild"
	case KindAirlock:
		return "Schleuse"
	case KindBerth:
		return "Koje"
	}
	return string(o.Kind)
}
