package world

import (
	"math/rand/v2"
	"sort"
)

// HazardMode decides which meteor showers come.
type HazardMode string

const (
	// HazardsRandom: seeded showers at any time (free play, and worlds from before the story).
	HazardsRandom HazardMode = "random"
	// HazardsStory: by day only the showers the story schedules, seeded showers only while the crew sleeps.
	HazardsStory HazardMode = "story"
)

// Config tunes the hazards. All times are station seconds.
type Config struct {
	Seed uint64
	// Hazards is the mode of a new world. Empty means HazardsRandom.
	Hazards HazardMode
	// FirstShower is when the first meteor shower starts.
	FirstShower float64
	// MinGap and MaxGap bound the quiet time between two showers.
	MinGap, MaxGap float64
	// WarningTime is how early the sensors see a shower coming.
	WarningTime float64
	// ShowerDuration is how long a shower lasts.
	ShowerDuration       float64
	MinHits, MaxHits     int
	MinDamage, MaxDamage int
	// SleepSpeed is the time-lapse factor during the sleep phase.
	SleepSpeed float64
}

// DefaultConfig is the tuning of the prototype. To be adjusted by playing.
func DefaultConfig(seed uint64) Config {
	return Config{
		Seed:           seed,
		FirstShower:    20 * 60,
		MinGap:         50 * 60,
		MaxGap:         110 * 60,
		WarningTime:    10 * 60,
		ShowerDuration: 4 * 60,
		MinHits:        2,
		MaxHits:        5,
		MinDamage:      15,
		MaxDamage:      35,
		SleepSpeed:     720,
	}
}

type hit struct {
	At     float64 `json:"at"`
	Damage int     `json:"damage"`
	// Roll in [0,1) picks the target among the objects that exist when the hit lands.
	Roll float64 `json:"roll"`
	// Target, if set, is the object to hit (scripted showers). Missing targets fall back to Roll.
	Target string `json:"target,omitempty"`
}

type shower struct {
	Index    int     `json:"index"`
	WarnAt   float64 `json:"warn_at"`
	Start    float64 `json:"start"`
	End      float64 `json:"end"`
	Hits     []hit   `json:"hits"`
	Scripted bool    `json:"scripted,omitempty"`
}

// ScriptedHit is one meteor of a shower the story plans.
type ScriptedHit struct {
	// After is the time from the start of the shower, in station seconds.
	After  float64
	Damage int
	// Target is the ID of the object to hit. A powered shield on its module takes the hit instead.
	Target string
}

// generateShower derives shower number index from the seed alone, so the same seed gives
// the same hazards no matter what the player does in between. prevEnd is the end of the shower
// before, or for index 0 the time the chain starts.
func generateShower(cfg Config, index int, prevEnd float64) shower {
	r := rand.New(rand.NewPCG(cfg.Seed, uint64(index)+1))
	gap := cfg.MinGap + r.Float64()*(cfg.MaxGap-cfg.MinGap)
	if index == 0 {
		gap = cfg.FirstShower
	}
	s := shower{Index: index, Start: prevEnd + gap}
	s.WarnAt = max(s.Start-cfg.WarningTime, prevEnd)
	s.End = s.Start + cfg.ShowerDuration
	n := cfg.MinHits + r.IntN(cfg.MaxHits-cfg.MinHits+1)
	for range n {
		s.Hits = append(s.Hits, hit{
			At:     s.Start + r.Float64()*cfg.ShowerDuration,
			Damage: cfg.MinDamage + r.IntN(cfg.MaxDamage-cfg.MinDamage+1),
			Roll:   r.Float64(),
		})
	}
	sort.Slice(s.Hits, func(i, j int) bool { return s.Hits[i].At < s.Hits[j].At })
	return s
}

// showerAt replays the chain of showers that starts at base up to index.
func showerAt(cfg Config, index int, base float64) shower {
	s := generateShower(cfg, 0, base)
	for i := 1; i <= index; i++ {
		s = generateShower(cfg, i, s.End)
	}
	return s
}

// scriptedShower builds a shower from the story's plan: the sensors warn at now, it starts after lead.
func scriptedShower(now, lead, duration float64, hits []ScriptedHit) shower {
	s := shower{Index: -1, WarnAt: now, Start: now + lead, End: now + lead + duration, Scripted: true}
	for _, h := range hits {
		s.Hits = append(s.Hits, hit{At: s.Start + min(h.After, duration), Damage: h.Damage, Target: h.Target})
	}
	sort.SliceStable(s.Hits, func(i, j int) bool { return s.Hits[i].At < s.Hits[j].At })
	return s
}
