package world

import (
	"fmt"
	"math"
	"sort"
)

// SetSpeed sets how many station seconds pass per real second.
func (w *World) SetSpeed(speed float64) error {
	if speed <= 0 || speed > 10000 || math.IsNaN(speed) {
		return invalid("speed", "muss zwischen 0 und 10000 liegen")
	}
	w.lock()
	defer w.unlock()
	w.p.Sim.Speed = speed
	w.pending.State = true
	w.saveMeta()
	return nil
}

// SetPaused stops or starts the clock. During the sleep phase the clock always runs.
func (w *World) SetPaused(paused bool) {
	w.lock()
	defer w.unlock()
	w.p.Sim.Paused = paused
	w.pending.State = true
	w.saveMeta()
}

// Sleep starts the sleep phase: time runs fast until the station time is hours later.
func (w *World) Sleep(hours float64) error {
	if hours <= 0 || hours > 24 {
		return invalid("hours", "muss zwischen 0 und 24 liegen")
	}
	w.lock()
	defer w.unlock()
	if w.p.Sim.Sleeping {
		return &Error{Code: "already_sleeping", Status: 409, Summary: "Die Crew schläft schon"}
	}
	w.p.Sim.Sleeping = true
	w.p.Sim.SleepUntil = w.p.Sim.StationTime + hours*3600
	w.p.Night = &nightStats{Start: w.p.Sim.StationTime, Destroyed: []string{}}
	if w.p.Hazards == HazardsStory && w.p.Scripted == nil {
		w.restartRandomShowers() // the night brings the seeded showers, counted from now
	}
	w.log(LogSleep, fmt.Sprintf("Schlafphase beginnt. Weckzeit in %.0f Stunden.", hours), map[string]any{"until": w.p.Sim.SleepUntil})
	w.saveMeta()
	return nil
}

// Tick advances the clock by real seconds, using the current speed.
// While the station AI rebuilds what was lost, the clock waits for it (at most reconcileWait),
// so the next meteor does not land in the gap. That keeps nights fair and repeatable.
func (w *World) Tick(realSeconds float64) {
	w.lock()
	speed := w.p.Sim.Speed
	if w.p.Sim.Sleeping {
		speed = w.cfg.SleepSpeed
	} else if w.p.Sim.Paused {
		w.unlock()
		return
	}
	if w.waitForReconcile(realSeconds) {
		w.unlock()
		return
	}
	w.unlock()
	w.Advance(realSeconds * speed)
}

// Advance moves station time forward by dt seconds and plays all hazards that fall into it, in order.
// It is deterministic: the same seed and the same changes at the same station times give the same result.
func (w *World) Advance(dt float64) {
	if dt <= 0 {
		return
	}
	w.lock()
	defer w.unlock()
	target := w.p.Sim.StationTime + dt
	if w.p.Sim.Sleeping && target > w.p.Sim.SleepUntil {
		target = w.p.Sim.SleepUntil
	}
	changed := false
	for {
		at, step := w.nextStep()
		if at > target {
			break
		}
		if at > w.p.Sim.StationTime {
			w.p.Sim.StationTime = at
		}
		step()
		changed = true
	}
	w.p.Sim.StationTime = target
	if w.p.Sim.Sleeping && target >= w.p.Sim.SleepUntil {
		w.wake()
		changed = true
	}
	if changed || w.p.Sim.StationTime-w.lastSaved >= 60 {
		w.saveMeta()
	}
	w.pending.State = true
}

// nextStep returns the time and action of the next hazard step, or +Inf when no shower is coming.
func (w *World) nextStep() (float64, func()) {
	at, f := w.nextShowerStep()
	if t := w.nextSpinUp(); t < at {
		at, f = t, w.recompute
	}
	if t, id := w.nextDust(); t < at {
		at, f = t, func() { w.landDust(id) }
	}
	return at, f
}

// nextShowerStep returns the time and action of the next step of the shower the sensors track.
func (w *World) nextShowerStep() (float64, func()) {
	s := w.activeShower()
	switch {
	case s == nil:
		return math.Inf(1), nil
	case !w.p.Warned:
		return s.WarnAt, w.warn
	case !w.p.Started:
		return s.Start, w.startShower
	case w.p.HitIndex < len(s.Hits):
		return s.Hits[w.p.HitIndex].At, w.landHit
	default:
		return s.End, w.endShower
	}
}

// activeShower is the shower the sensors are tracking: a scripted one first, then the seeded chain.
// In story mode the seeded chain only runs at night.
func (w *World) activeShower() *shower {
	if w.p.Scripted != nil {
		return w.p.Scripted
	}
	if w.p.Hazards == HazardsStory && !w.p.Sim.Sleeping {
		return nil
	}
	return &w.shower
}

func (w *World) warn() {
	s := w.activeShower()
	w.p.Warned = true
	mins := (s.Start - w.p.Sim.StationTime) / 60
	w.log(LogWarning, fmt.Sprintf("Sensoren: Meteoritenschauer in %.0f Minuten, etwa %d Einschläge erwartet.", mins, len(s.Hits)),
		map[string]any{"start": s.Start, "expected_hits": len(s.Hits), "scripted": s.Scripted})
}

func (w *World) startShower() {
	s := w.activeShower()
	w.p.Started = true
	w.log(LogShower, "Meteoritenschauer beginnt.", map[string]any{"phase": "start", "index": s.Index, "scripted": s.Scripted})
}

func (w *World) endShower() {
	s := w.activeShower()
	w.log(LogShower, "Meteoritenschauer vorbei.", map[string]any{"phase": "end", "index": s.Index, "scripted": s.Scripted})
	w.p.HitIndex, w.p.Warned, w.p.Started = 0, false, false
	if s.Scripted {
		w.p.Scripted = nil
		return
	}
	w.p.Shower++
	w.shower = generateShower(w.cfg, w.p.Shower, w.shower.End)
}

// restartRandomShowers starts the seeded chain anew from the current station time.
func (w *World) restartRandomShowers() {
	w.p.HazardBase = w.p.Sim.StationTime
	w.p.Shower = 0
	w.p.HitIndex, w.p.Warned, w.p.Started = 0, false, false
	w.shower = showerAt(w.cfg, 0, w.p.HazardBase)
}

// landHit resolves one meteor hit. Targets are modules and solar arrays; a powered shield on the
// target's module takes the hit instead.
func (w *World) landHit() {
	h := w.activeShower().Hits[w.p.HitIndex]
	w.p.HitIndex++
	if w.p.Night != nil {
		w.p.Night.Hits++
	}

	target := w.pickTarget(h)
	if target == nil {
		w.log(LogHit, "Einschlag ins Leere.", map[string]any{"damage": h.Damage})
		return
	}

	moduleID := target.ID
	if target.Kind != KindModule {
		moduleID = target.ModuleID
	}
	struck := target
	if sh := w.activeShield(moduleID); sh != nil {
		struck = sh
		if w.p.Night != nil {
			w.p.Night.Absorbed++
		}
	}

	damage := hitDamage(h.Damage, struck)
	struck.Health -= damage
	if struck.Kind == KindModule && struck.Health < 10 {
		struck.Health = 10 // the hull holds in the prototype
	}
	data := map[string]any{"target": target.ID, "struck": struck.ID, "damage": damage, "health": max(struck.Health, 0)}

	if struck.Health <= 0 {
		data["destroyed"] = true
		w.log(LogHit, fmt.Sprintf("Einschlag! %s „%s“ zerstört.", label(struck), struck.Name), data)
		w.destroy(struck)
		return
	}
	w.saveObject(struck)
	w.recompute()
	msg := fmt.Sprintf("Einschlag! %s „%s“ beschädigt, noch %d %%.", label(struck), struck.Name, struck.Health)
	if struck.Kind == KindModule && struck.Health == 10 {
		msg = fmt.Sprintf("Einschlag! Die Hülle von Modul „%s“ hält gerade noch. Notreparatur nötig.", struck.Name)
	}
	w.log(LogHit, msg, data)
}

// pickTarget finds what a hit aims at: the scripted target if it still exists, else a module or
// solar array chosen by the roll.
func (w *World) pickTarget(h hit) *Object {
	if o, ok := w.objects[h.Target]; ok && h.Target != "" {
		return o
	}
	var candidates []*Object
	for _, o := range w.objects {
		if o.Kind == KindModule || o.Kind == KindSolarArray {
			candidates = append(candidates, o)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID < candidates[j].ID })
	return candidates[int(h.Roll*float64(len(candidates)))]
}

// hitDamage is what a meteor does to the object it strikes. A strong shield takes less
// (strength 100 halves the damage, strength 50 takes it in full), and anything built by hand
// takes double: welded on in a hurry, it has no proper mounting.
func hitDamage(base int, struck *Object) int {
	damage := base
	if struck.Kind == KindShield {
		damage = damage * (150 - struck.Strength) / 100
		if struck.Model == ModelMk2 {
			damage /= 2
		}
	}
	if struck.Origin == OriginProvisional {
		damage *= 2
	}
	return max(damage, 1)
}

// activeShield returns the shield of a module that holds (powered, spun up) with the most health, or nil.
func (w *World) activeShield(moduleID string) *Object {
	var best *Object
	for _, o := range w.objects {
		if o.Kind == KindShield && o.ModuleID == moduleID && o.Status != StatusUnpowered && o.Status != StatusStarting {
			if best == nil || o.Health > best.Health || (o.Health == best.Health && o.ID < best.ID) {
				best = o
			}
		}
	}
	return best
}

func (w *World) destroy(o *Object) {
	w.remove(o)
	if w.p.Night != nil {
		w.p.Night.Destroyed = append(w.p.Night.Destroyed, o.ID)
	}
	if o.Origin == OriginDeclared {
		w.p.Reconcile.Pending = true // the code now describes more than exists
	}
	w.recompute()
	w.log(LogDestroyed, fmt.Sprintf("%s „%s“ ist verloren.", label(o), o.Name), map[string]any{"id": o.ID, "origin": o.Origin})
}

// wake ends the sleep phase: provisional objects do not survive the night, then the morning report.
func (w *World) wake() {
	var vanished []string
	for _, o := range w.list("") {
		if o.Origin == OriginProvisional {
			vanished = append(vanished, o.ID)
			w.remove(w.objects[o.ID])
			w.log(LogVanished, fmt.Sprintf("Provisorium %s „%s“ hat die Nacht nicht überstanden.", label(o), o.Name), map[string]any{"id": o.ID})
		}
	}
	w.recompute()

	n := w.p.Night
	if n == nil {
		n = &nightStats{}
	}
	var damaged []string
	for _, o := range w.list("") {
		if o.Health < 100 {
			damaged = append(damaged, o.ID)
		}
	}
	msg := fmt.Sprintf("Morgenbericht: %d Einschläge, %d davon vom Schild abgefangen, %d Objekte verloren, %d von MIRA neu gebaut, %d Provisorien verschwunden, %d beschädigt.",
		n.Hits, n.Absorbed, len(n.Destroyed), n.Rebuilt, len(vanished), len(damaged))
	w.log(LogMorning, msg, map[string]any{
		"hits": n.Hits, "absorbed": n.Absorbed, "destroyed": n.Destroyed, "rebuilt": n.Rebuilt,
		"vanished": vanished, "damaged": damaged, "since": n.Start,
	})
	w.p.Sim.Sleeping = false
	w.p.Sim.SleepUntil = 0
	w.p.Night = nil
	if w.p.Hazards == HazardsStory && w.p.Scripted == nil {
		w.p.HitIndex, w.p.Warned, w.p.Started = 0, false, false // a shower cut off by the morning is over
	}
}
