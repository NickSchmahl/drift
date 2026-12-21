// Package world holds the station state and the simulation. It is the only place with game logic.
package world

// Origin says how an object came into existence. It decides what survives hazards.
type Origin string

const (
	// OriginDeclared objects were created from code (via the provider).
	OriginDeclared Origin = "declared"
	// OriginProvisional objects were built by hand in click-build mode. They do not last.
	OriginProvisional Origin = "provisional"
	// OriginLegacy objects were built by the previous crew and are not in any code yet.
	OriginLegacy Origin = "legacy"
)

func (o Origin) valid() bool {
	return o == OriginDeclared || o == OriginProvisional || o == OriginLegacy
}

// Kind is the object type. It matches the resource names of the provider without the "station_" prefix.
type Kind string

const (
	KindModule     Kind = "module"
	KindSolarArray Kind = "solar_array"
	KindShield     Kind = "shield"
	// KindAirlock is the lock of a dock module. Ships dock only where there is one.
	KindAirlock Kind = "airlock"
	// KindBerth is a bunk in a habitat for one person. Life support draws energy.
	KindBerth Kind = "berth"
)

// Shield models. Mk2 came with the ferry: it takes half the damage, draws more and needs a while to
// spin up after it is built.
const (
	ModelMk1 = "mk1"
	ModelMk2 = "mk2"
)

var shieldModels = map[string]bool{ModelMk1: true, ModelMk2: true}

// spinUp is how long a new Mk2 shield needs before it holds, in station seconds.
const spinUp = 2 * 60

// berthDraw is the life support of one berth.
const berthDraw = 2

// Module kinds.
var moduleKinds = map[string]bool{"habitat": true, "lab": true, "dock": true, "storage": true, "datacenter": true}

// Docking ports of a module.
var ports = map[string]bool{"north": true, "east": true, "south": true, "west": true}

// Object status values.
const (
	StatusOnline    = "online"
	StatusDamaged   = "damaged"
	StatusUnpowered = "unpowered"
	// StatusStarting: a Mk2 shield spinning up. It draws energy but does not hold yet.
	StatusStarting = "starting"
)

// Object is one thing in the world. Attributes that only some kinds use are omitted in JSON when empty.
type Object struct {
	ID     string `json:"id"`
	Kind   Kind   `json:"kind"`
	Name   string `json:"name"`
	Origin Origin `json:"origin"`
	// Health is 0..100. At 0 the object is destroyed and removed.
	Health int `json:"health"`
	// Status is derived from health and the energy budget, see World.recompute.
	Status    string  `json:"status"`
	CreatedAt float64 `json:"created_at"`

	// module
	ModuleKind string `json:"module_kind,omitempty"`
	ParentID   string `json:"parent_id,omitempty"`
	Port       string `json:"port,omitempty"`

	// solar_array, shield
	ModuleID string `json:"module_id,omitempty"`

	// solar_array: energy produced at full health.
	Capacity int `json:"capacity,omitempty"`

	// shield: 1..100. Consumes Strength/2 energy (Mk1).
	Strength int `json:"strength,omitempty"`
	// shield: mk1 or mk2.
	Model string `json:"model,omitempty"`

	// berth: who sleeps here (a name from the ferry's passenger list) and whether they moved in.
	Occupant string `json:"occupant,omitempty"`
	Occupied bool   `json:"occupied,omitempty"`
}

// PowerDraw is the energy an object needs to run.
func (o *Object) PowerDraw() int {
	switch o.Kind {
	case KindShield:
		return ShieldDraw(o.Model, o.Strength)
	case KindBerth:
		return berthDraw
	}
	return 0
}

// ShieldDraw is the energy a shield of a model and strength draws: Mk1 half its strength,
// Mk2 three quarters, both rounded up. The provider function power_for uses the same formula.
func ShieldDraw(model string, strength int) int {
	if model == ModelMk2 {
		return (3*strength + 3) / 4
	}
	return (strength + 1) / 2
}

// PowerOutput is the energy an object currently produces. Damaged panels produce less.
func (o *Object) PowerOutput() int {
	if o.Kind == KindSolarArray {
		return o.Capacity * o.Health / 100
	}
	return 0
}

// Energy is the station's energy budget.
type Energy struct {
	Production  int `json:"production"`
	Demand      int `json:"demand"`
	Consumption int `json:"consumption"`
}

// LogEntry is one line in the station logbook.
type LogEntry struct {
	ID          int64          `json:"id"`
	StationTime float64        `json:"station_time"`
	Type        string         `json:"type"`
	Message     string         `json:"message"`
	Data        map[string]any `json:"data,omitempty"`
}

// Logbook entry types.
const (
	LogCreated   = "created"
	LogUpdated   = "updated"
	LogDeleted   = "deleted"
	LogRepaired  = "repaired"
	LogAdopted   = "adopted"
	LogDestroyed = "destroyed"
	LogHit       = "hit"
	LogWarning   = "sensor_warning"
	LogShower    = "shower"
	LogSleep     = "sleep"
	LogMorning   = "morning_report"
	LogVanished  = "vanished"
	LogReconcile = "reconcile"
	LogFerry     = "ferry"
	LogDust      = "dust"
)

// SimState describes the clock.
type SimState struct {
	StationTime float64 `json:"station_time"`
	Speed       float64 `json:"speed"`
	Paused      bool    `json:"paused"`
	Sleeping    bool    `json:"sleeping"`
	SleepUntil  float64 `json:"sleep_until,omitempty"`
	Seed        uint64  `json:"seed"`
	// Warning is set while sensors see an incoming shower.
	Warning *Warning `json:"warning,omitempty"`
	// ShowerActive is true while meteors are coming in.
	ShowerActive bool `json:"shower_active"`
	// Game is the number of the current game, see World.Reset.
	Game    int        `json:"game"`
	Hazards HazardMode `json:"hazards"`
	// ReconcileWait is true while the clock holds for the station AI to rebuild what was lost.
	ReconcileWait bool `json:"reconcile_wait"`
}

// Warning is what the sensors know about the next shower.
type Warning struct {
	Start        float64 `json:"start"`
	ExpectedHits int     `json:"expected_hits"`
}

// Snapshot is the complete visible state, sent to the client.
type Snapshot struct {
	Sim       SimState  `json:"sim"`
	Energy    Energy    `json:"energy"`
	Objects   []*Object `json:"objects"`
	Reconcile Reconcile `json:"reconcile"`
	// Ferry is set while the supply ferry is around.
	Ferry *Ferry `json:"ferry,omitempty"`
	// Dust is true while the station drifts through a dust stream.
	Dust bool `json:"dust,omitempty"`
}
