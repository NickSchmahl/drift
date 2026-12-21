// Command world-api runs the Drift world: the only place with game logic.
//
// Configuration via environment:
//
//	DRIFT_ADDR   listen address (default ":8080")
//	DRIFT_DB     SQLite file (default "drift.db")
//	DRIFT_SEED   seed for hazards of a new station (default 1; an existing database keeps its seed)
//	DRIFT_SPEED  station seconds per real second, overrides the saved speed if set
//	DRIFT_DEV    1 enables routes for tests that steer the world without the story
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/NickSchmahl/drift/world-api/internal/api"
	"github.com/NickSchmahl/drift/world-api/internal/store"
	"github.com/NickSchmahl/drift/world-api/internal/story"
	"github.com/NickSchmahl/drift/world-api/internal/world"
)

func main() {
	addr := env("DRIFT_ADDR", ":8080")
	dbPath := env("DRIFT_DB", "drift.db")
	seed, err := strconv.ParseUint(env("DRIFT_SEED", "1"), 10, 64)
	if err != nil {
		log.Fatalf("DRIFT_SEED: %v", err)
	}

	db, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("Datenbank %s: %v", dbPath, err)
	}
	defer db.Close()
	loaded, err := db.Load()
	if err != nil {
		log.Fatalf("Datenbank laden: %v", err)
	}
	cfg := world.DefaultConfig(seed)
	cfg.Hazards = world.HazardsStory // a new game starts with the story
	w, err := world.New(cfg, db, loaded)
	if err != nil {
		log.Fatalf("Welt: %v", err)
	}
	campaign, err := story.New(w, db, loaded.Meta[story.MetaKey])
	if err != nil {
		log.Fatalf("Story: %v", err)
	}
	if v := os.Getenv("DRIFT_SPEED"); v != "" {
		speed, err := strconv.ParseFloat(v, 64)
		if err == nil {
			err = w.SetSpeed(speed)
		}
		if err != nil {
			log.Fatalf("DRIFT_SPEED: %v", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go runClock(ctx, w)
	storyDone := make(chan struct{})
	go func() { campaign.Run(ctx); close(storyDone) }()
	defer func() { stop(); <-storyDone }() // runs before db.Close: the story saves until it stops

	server := api.New(w, campaign, db)
	server.Dev = os.Getenv("DRIFT_DEV") == "1"
	srv := &http.Server{Addr: addr, Handler: server.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	sim := w.Sim()
	log.Printf("Welt-API auf %s, Datenbank %s, Seed %d, Stationszeit %.0f s, Tempo %.0fx", addr, dbPath, sim.Seed, sim.StationTime, sim.Speed)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// runClock advances the world with real time.
func runClock(ctx context.Context, w *world.World) {
	const step = 100 * time.Millisecond
	t := time.NewTicker(step)
	defer t.Stop()
	last := time.Now()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-t.C:
			w.Tick(now.Sub(last).Seconds())
			last = now
		}
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
