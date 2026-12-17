package world

import (
	"math/rand/v2"
	"sort"
)

// Config tunes the hazards. All times are station seconds.
type Config struct {
	Seed uint64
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
		MinGap:         40 * 60,
		MaxGap:         100 * 60,
		WarningTime:    10 * 60,
		ShowerDuration: 4 * 60,
		MinHits:        3,
		MaxHits:        7,
		MinDamage:      20,
		MaxDamage:      45,
		SleepSpeed:     1200,
	}
}

type hit struct {
	At     float64 `json:"at"`
	Damage int     `json:"damage"`
	// Roll in [0,1) picks the target among the objects that exist when the hit lands.
	Roll float64 `json:"roll"`
}

type shower struct {
	Index int     `json:"index"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Hits  []hit   `json:"hits"`
}

// generateShower derives shower number index from the seed alone, so the same seed gives
// the same hazards no matter what the player does in between.
func generateShower(cfg Config, index int, prevEnd float64) shower {
	r := rand.New(rand.NewPCG(cfg.Seed, uint64(index)+1))
	gap := cfg.MinGap + r.Float64()*(cfg.MaxGap-cfg.MinGap)
	if index == 0 {
		gap = cfg.FirstShower
	}
	s := shower{Index: index, Start: prevEnd + gap}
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

// showerAt replays the chain of showers up to index.
func showerAt(cfg Config, index int) shower {
	s := generateShower(cfg, 0, 0)
	for i := 1; i <= index; i++ {
		s = generateShower(cfg, i, s.End)
	}
	return s
}
