package world

// Game-level controls: a new game, the hazard mode and showers the story plans.

// Reset starts a new game: the station of the previous crew, an empty logbook, the next game number.
// The shell container sees the new number and archives the player's files.
func (w *World) Reset() error {
	w.lock()
	defer w.unlock()
	if w.store != nil {
		if err := w.store.Reset(); err != nil {
			return err
		}
	}
	game := w.p.Game + 1
	for id := range w.objects {
		delete(w.objects, id)
	}
	w.init()
	w.p.Game = game
	w.waited = 0
	w.pending = Update{Reset: true, State: true}
	if err := w.setupScenario(); err != nil {
		return err
	}
	w.saveMeta()
	return nil
}

// init sets the persisted state of a fresh world.
func (w *World) init() {
	mode := w.cfg.Hazards
	if mode == "" {
		mode = HazardsRandom
	}
	w.p = persisted{
		Sim:      SimState{Speed: 30, Seed: w.cfg.Seed},
		Counters: map[Kind]int{},
		Hazards:  mode,
		// Without the story there is nobody to unlock the loop.
		Reconcile: Reconcile{Unlocked: mode == HazardsRandom},
	}
	w.shower = showerAt(w.cfg, 0, 0)
}

// SetHazards switches the hazard mode. Switching to random starts the seeded chain from now.
func (w *World) SetHazards(mode HazardMode) error {
	if mode != HazardsRandom && mode != HazardsStory {
		return invalid("hazards", "muss random oder story sein")
	}
	w.lock()
	defer w.unlock()
	if w.p.Hazards == mode {
		return nil
	}
	w.p.Hazards = mode
	if mode == HazardsRandom {
		w.p.Reconcile.Unlocked = true
	}
	if mode == HazardsRandom && w.p.Scripted == nil && !w.p.Warned {
		w.restartRandomShowers()
	}
	if mode == HazardsStory && w.p.Scripted == nil && w.p.Warned {
		w.callOffShower()
	}
	w.pending.State = true
	w.saveMeta()
	return nil
}

// ScheduleShower plans a shower: the sensors warn now, it starts after lead station seconds and
// lasts duration. Only one shower can be tracked at a time.
func (w *World) ScheduleShower(lead, duration float64, hits []ScriptedHit) error {
	if lead < 0 || duration <= 0 || len(hits) == 0 {
		return invalid("shower", "Vorlauf, Dauer und Einschläge nötig")
	}
	w.lock()
	defer w.unlock()
	if w.p.Scripted != nil || w.p.Warned {
		return &Error{Code: "shower_pending", Status: 409, Summary: "Es ist schon ein Schauer unterwegs"}
	}
	s := scriptedShower(w.p.Sim.StationTime, lead, duration, hits)
	w.p.Scripted = &s
	w.p.HitIndex, w.p.Warned, w.p.Started = 0, false, false
	w.pending.State = true
	w.saveMeta()
	return nil
}

// callOffShower ends a seeded shower the sensors already reported, because by day the story now
// decides which showers come. Otherwise it would block the showers the story plans.
func (w *World) callOffShower() {
	if w.p.Started {
		w.log(LogShower, "Meteoritenschauer vorbei.", map[string]any{"phase": "end", "index": w.shower.Index, "scripted": false})
	} else {
		w.log(LogWarning, "Sensoren: Der gemeldete Schauer zieht vorbei.", map[string]any{"cancelled": true})
	}
	w.p.HitIndex, w.p.Warned, w.p.Started = 0, false, false
}
