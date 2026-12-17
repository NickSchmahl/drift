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
	w.log(LogSleep, fmt.Sprintf("Schlafphase beginnt. Weckzeit in %.0f Stunden.", hours), map[string]any{"until": w.p.Sim.SleepUntil})
	w.saveMeta()
	return nil
}

// Tick advances the clock by real seconds, using the current speed.
func (w *World) Tick(realSeconds float64) {
	w.lock()
	speed := w.p.Sim.Speed
	if w.p.Sim.Sleeping {
		speed = w.cfg.SleepSpeed
	} else if w.p.Sim.Paused {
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

// nextStep returns the time and action of the next hazard step.
func (w *World) nextStep() (float64, func()) {
	s := &w.shower
	switch {
	case !w.p.Warned:
		return math.Max(s.Start-w.cfg.WarningTime, 0), w.warn
	case !w.p.Started:
		return s.Start, w.startShower
	case w.p.HitIndex < len(s.Hits):
		return s.Hits[w.p.HitIndex].At, w.landHit
	default:
		return s.End, w.endShower
	}
}

func (w *World) warn() {
	w.p.Warned = true
	mins := (w.shower.Start - w.p.Sim.StationTime) / 60
	w.log(LogWarning, fmt.Sprintf("Sensoren: Meteoritenschauer in %.0f Minuten, etwa %d Einschläge erwartet.", mins, len(w.shower.Hits)),
		map[string]any{"start": w.shower.Start, "expected_hits": len(w.shower.Hits)})
}

func (w *World) startShower() {
	w.p.Started = true
	w.log(LogShower, "Meteoritenschauer beginnt.", map[string]any{"phase": "start", "index": w.shower.Index})
}

func (w *World) endShower() {
	w.log(LogShower, "Meteoritenschauer vorbei.", map[string]any{"phase": "end", "index": w.shower.Index})
	w.p.Shower++
	w.p.HitIndex, w.p.Warned, w.p.Started = 0, false, false
	w.shower = generateShower(w.cfg, w.p.Shower, w.shower.End)
}

// landHit resolves one meteor hit. Targets are modules and solar arrays; a powered shield on the
// target's module takes the hit instead. Provisional objects are destroyed by any hit.
func (w *World) landHit() {
	h := w.shower.Hits[w.p.HitIndex]
	w.p.HitIndex++
	if w.p.Night != nil {
		w.p.Night.Hits++
	}

	var candidates []*Object
	for _, o := range w.objects {
		if o.Kind == KindModule || o.Kind == KindSolarArray {
			candidates = append(candidates, o)
		}
	}
	if len(candidates) == 0 {
		w.log(LogHit, "Einschlag ins Leere.", map[string]any{"damage": h.Damage})
		return
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID < candidates[j].ID })
	target := candidates[int(h.Roll*float64(len(candidates)))]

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

	damage := h.Damage
	if struck.Origin == OriginProvisional {
		damage = struck.Health
	}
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

// activeShield returns the powered shield of a module with the most health, or nil.
func (w *World) activeShield(moduleID string) *Object {
	var best *Object
	for _, o := range w.objects {
		if o.Kind == KindShield && o.ModuleID == moduleID && o.Status != StatusUnpowered {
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
	msg := fmt.Sprintf("Morgenbericht: %d Einschläge, %d davon vom Schild abgefangen, %d Objekte verloren, %d Provisorien verschwunden, %d beschädigt.",
		n.Hits, n.Absorbed, len(n.Destroyed), len(vanished), len(damaged))
	w.log(LogMorning, msg, map[string]any{
		"hits": n.Hits, "absorbed": n.Absorbed, "destroyed": n.Destroyed, "vanished": vanished, "damaged": damaged,
		"since": n.Start,
	})
	w.p.Sim.Sleeping = false
	w.p.Sim.SleepUntil = 0
	w.p.Night = nil
}
