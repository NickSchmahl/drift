// Package story runs the campaign: chapters made of steps, the station AI's lines, objectives and
// tiered hints. It watches the world and what the player's tools report, and only advances when the
// real state says a step is done. All texts are local and rule-based.
package story

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/NickSchmahl/drift/world-api/internal/coderead"
	"github.com/NickSchmahl/drift/world-api/internal/world"
)

// Store persists the story's progress.
type Store interface {
	SaveMeta(key string, value []byte) error
}

// MetaKey is where the progress is stored.
const MetaKey = "story"

// Message is one line of dialogue. The client shows them in order.
type Message struct {
	ID   int    `json:"id"`
	From string `json:"from"`
	Text string `json:"text"`
	// Kind is "story", "hint" or "milestone".
	Kind string `json:"kind"`
}

// State is what the client and the shell see of the story.
type State struct {
	Chapter   string    `json:"chapter"`
	Step      string    `json:"step"`
	Index     int       `json:"index"`
	Total     int       `json:"total"`
	Objective string    `json:"objective"`
	Messages  []Message `json:"messages"`
	HintsLeft int       `json:"hints_left"`
	Complete  bool      `json:"complete"`
	// Recap is what the chapter taught, for the client's closing card. Only once complete.
	Recap []string `json:"recap,omitempty"`
	// Next is the title of the next chapter, once this one is complete and if there is one.
	// The client starts it with the signal next_chapter.
	Next string `json:"next,omitempty"`
	// Achievements lists every achievement and whether it is unlocked.
	Achievements []Achievement `json:"achievements"`
	// Handbook counts the field handbook's pages. The pages themselves come from /v1/handbook.
	Handbook HandbookSummary `json:"handbook"`
}

// progress is the persisted part of the story.
type progress struct {
	// Chapter indexes chapters; old saves without it are in chapter one.
	Chapter   int             `json:"chapter"`
	Step      int             `json:"step"`
	Messages  []Message       `json:"messages"`
	HintLevel int             `json:"hint_level"`
	Seen      map[string]bool `json:"seen"` // facts since the current step began
	Ever      map[string]bool `json:"ever"` // facts since the game began
	// LastToolError is the code of the last world error a tool ran into, e.g. energy_budget_exceeded.
	LastToolError string `json:"last_tool_error,omitempty"`
	// LastFailed is set while the last tofu command failed.
	LastFailed bool `json:"last_failed,omitempty"`
	// Morning is the data of the last morning report.
	Morning map[string]any `json:"morning,omitempty"`
	// BadType is a resource or data type with a hyphen from the last tofu command, e.g.
	// station-shield: tofu then looks for a provider of that name. Hints point it out first.
	BadType string `json:"bad_type,omitempty"`
	// Mark is a number a chapter remembers at its start, e.g. how many commits the logbook had.
	Mark     int  `json:"mark,omitempty"`
	Complete bool `json:"complete"`
	// Achieved holds the unlocked achievements, Counts what they count (repairs, calm nights, ...).
	Achieved map[string]bool `json:"achieved,omitempty"`
	Counts   map[string]int  `json:"counts,omitempty"`
	// Pages holds the unlocked handbook pages with the example that unlocked them.
	Pages    map[string]coderead.Example `json:"pages,omitempty"`
	LastPage string                      `json:"last_page,omitempty"`
	// Applied holds the code facts of the last successful tofu apply: what the code uses now.
	Applied map[string]bool `json:"applied,omitempty"`
}

func newProgress() progress {
	return progress{Seen: map[string]bool{}, Ever: map[string]bool{}, Achieved: map[string]bool{}, Counts: map[string]int{},
		Pages: map[string]coderead.Example{}}
}

// Engine runs one chapter. All changes happen on its own goroutine, fed by a queue: the world calls
// back while it holds no lock, and the story may call into the world without deadlocking.
type Engine struct {
	world    *world.World
	store    Store
	chapters []chapter

	qmu   sync.Mutex
	queue []job
	wake  chan struct{}

	p progress // owned by the run goroutine

	smu       sync.RWMutex
	state     State
	listeners []func(State)
}

// New creates the engine. saved is the stored progress, or nil for a new game.
func New(w *world.World, store Store, saved []byte) (*Engine, error) {
	e := &Engine{world: w, store: store, chapters: campaign(), wake: make(chan struct{}, 1)}
	fresh := saved == nil
	if fresh {
		e.p = newProgress()
	} else if err := json.Unmarshal(saved, &e.p); err != nil {
		return nil, fmt.Errorf("Story-Fortschritt lesen: %w", err)
	}
	if e.p.Seen == nil || e.p.Ever == nil {
		e.p.Seen, e.p.Ever = map[string]bool{}, map[string]bool{}
	}
	if e.p.Achieved == nil || e.p.Counts == nil {
		e.p.Achieved, e.p.Counts = map[string]bool{}, map[string]int{}
	}
	if e.p.Pages == nil {
		e.p.Pages = map[string]coderead.Example{}
	}
	e.p.Chapter = min(max(e.p.Chapter, 0), len(e.chapters)-1)
	e.p.Step = min(e.p.Step, len(e.chapter().steps)-1)
	if fresh {
		e.enter()
	}
	e.achievementsFromWorld(w.Snapshot()) // a saved station may already deserve some
	e.publish()
	w.OnUpdate(func(u world.Update) { e.enqueue(func() { e.onWorld(u) }) })
	return e, nil
}

// job is one queued change. done, if set, is closed once the change is saved and published.
type job struct {
	f    func()
	done chan struct{}
}

// Run processes events until ctx ends.
func (e *Engine) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-e.wake:
		}
		for {
			j, ok := e.dequeue()
			if !ok {
				break
			}
			j.f()
			e.advance()
			e.save()
			e.publish()
			if j.done != nil {
				close(j.done)
			}
		}
	}
}

func (e *Engine) enqueue(f func()) { e.push(job{f: f}) }

func (e *Engine) push(j job) {
	e.qmu.Lock()
	e.queue = append(e.queue, j)
	e.qmu.Unlock()
	select {
	case e.wake <- struct{}{}:
	default:
	}
}

func (e *Engine) dequeue() (job, bool) {
	e.qmu.Lock()
	defer e.qmu.Unlock()
	if len(e.queue) == 0 {
		return job{}, false
	}
	j := e.queue[0]
	e.queue = e.queue[1:]
	return j, true
}

// call runs f on the engine's goroutine and waits until its effects are published.
func (e *Engine) call(f func()) {
	done := make(chan struct{})
	e.push(job{f: f, done: done})
	<-done
}

// Sync waits until everything queued so far is processed. For tests and for answers that should
// reflect a report the caller just made.
func (e *Engine) Sync() { e.call(func() {}) }

// --- inputs ---

// Signal records a fact only the client knows, e.g. that the device was opened.
// The signal next_chapter starts the next chapter once the current one is complete.
func (e *Engine) Signal(name string) error {
	if name == signalNextChapter {
		e.enqueue(e.nextChapter)
		return nil
	}
	if !clientSignals[name] {
		return &world.Error{Code: "invalid", Status: 400, Summary: "Unbekanntes Signal", Detail: name, Field: "name"}
	}
	e.enqueue(func() { e.learn(name) })
	return nil
}

// Command records a command line the player ran.
func (e *Engine) Command(c Command) {
	e.enqueue(func() {
		if runsTofu(c.Line) {
			e.p.LastFailed = c.Exit != 0
			e.p.BadType = ""
			if c.Exit != 0 {
				e.p.BadType = hyphenType(c.Config)
			}
			if c.Exit == 0 {
				e.p.LastToolError = ""
			}
		}
		facts := commandFacts(c)
		for _, f := range facts {
			e.learn(f)
			if f == factTofuApplyOK {
				e.count(countApplies, 1)
			}
		}
		e.achievementsFromCommand(c, facts)
		e.tofuCalls(c)
	})
}

// ToolError records a rule violation a tool ran into, so hints can refer to it.
func (e *Engine) ToolError(code string) {
	e.enqueue(func() {
		e.p.LastToolError = code
		e.count("error:"+code, 1)
	})
}

// Hint returns the next hint for the current step and adds it to the dialogue.
// A hint that fits the situation comes first; otherwise the next tier: question, tool, explanation.
func (e *Engine) Hint() Message {
	var m Message
	e.call(func() {
		s := e.current()
		c := e.context()
		text := ""
		if t := e.p.BadType; t != "" {
			// tofu nimmt alles vor dem ersten Unterstrich als Namen des Providers.
			text = fmt.Sprintf("`%s` gibt es nicht. Ressourcentypen schreiben sich mit Unterstrich: `%s`. Mit Bindestrich sucht tofu einen Provider namens „%s“ und findet keinen.",
				t, strings.ReplaceAll(t, "-", "_"), strings.SplitN(t, "_", 2)[0])
		}
		for _, sit := range s.situational {
			if text != "" {
				break
			}
			if sit.when(c) {
				text = sit.text
				break
			}
		}
		if text == "" && e.p.HintLevel < len(s.hints) {
			text = s.hints[e.p.HintLevel]
			e.p.HintLevel++
		}
		if text == "" {
			text = "Mehr weiß ich gerade auch nicht. Lies die letzte Fehlermeldung genau, sie hat meistens recht."
			if len(s.hints) == 0 {
				text = "Hier brauchst du keinen Hinweis. Es läuft."
			}
		}
		m = e.say("MIRA", text, "hint")
	})
	return m
}

// State returns the current state.
func (e *Engine) State() State {
	e.smu.RLock()
	defer e.smu.RUnlock()
	s := e.state
	s.Messages = append([]Message(nil), s.Messages...)
	return s
}

// OnChange registers a listener, called on the engine's goroutine after each change.
func (e *Engine) OnChange(f func(State)) {
	e.smu.Lock()
	defer e.smu.Unlock()
	e.listeners = append(e.listeners, f)
}

// --- the run goroutine ---

func (e *Engine) onWorld(u world.Update) {
	if u.Reset {
		e.p = newProgress()
		e.enter()
	}
	for _, l := range u.Logs {
		switch l.Type {
		case world.LogShower:
			if l.Data["phase"] == "start" {
				e.learn(factShowerStart)
			} else {
				e.learn(factShowerEnd)
			}
		case world.LogSleep:
			e.learn(factSleep)
		case world.LogMorning:
			e.p.Morning = l.Data
			e.learn(factMorning)
		case world.LogAdopted:
			e.learn(factAdopted)
		}
		e.achievementsFromLog(l)
	}
	if len(u.Logs) > 0 {
		e.achievementsFromWorld(e.world.Snapshot())
	}
}

// nextChapter starts the next chapter, if the current one is complete and there is a next one.
func (e *Engine) nextChapter() {
	if !e.p.Complete || e.p.Chapter >= len(e.chapters)-1 {
		return
	}
	e.p.Chapter++
	e.p.Step = 0
	e.p.Complete = false
	e.p.Mark = 0
	e.enter()
}

func (e *Engine) learn(fact string) {
	e.p.Seen[fact] = true
	e.p.Ever[fact] = true
}

// advance moves on while the current step is done. A step's actions may finish the next one too.
func (e *Engine) advance() {
	for !e.p.Complete {
		if !e.current().done(e.context()) {
			return
		}
		if e.p.Step == len(e.chapter().steps)-1 {
			e.p.Complete = true
			e.chapter().complete(e.context())
			return
		}
		e.p.Step++
		e.enter()
	}
}

// enter starts the current step: fresh facts, its lines and its actions.
func (e *Engine) enter() {
	e.p.Seen = map[string]bool{}
	e.p.HintLevel = 0
	s := e.current()
	if s.enter != nil {
		s.enter(e.context())
	}
}

func (e *Engine) chapter() *chapter { return &e.chapters[e.p.Chapter] }

func (e *Engine) current() *step { return &e.chapter().steps[e.p.Step] }

func (e *Engine) context() *ctx { return &ctx{e: e, snap: e.world.Snapshot()} }

func (e *Engine) say(from, text, kind string) Message {
	id := 1
	if n := len(e.p.Messages); n > 0 {
		id = e.p.Messages[n-1].ID + 1
	}
	m := Message{ID: id, From: from, Text: text, Kind: kind}
	e.p.Messages = append(e.p.Messages, m)
	return m
}

func (e *Engine) save() {
	if e.store == nil {
		return
	}
	b, err := json.Marshal(e.p)
	if err == nil {
		err = e.store.SaveMeta(MetaKey, b)
	}
	if err != nil {
		panic(fmt.Sprintf("Story speichern: %v", err))
	}
}

func (e *Engine) publish() {
	s := e.current()
	ch := e.chapter()
	st := State{
		Chapter:   ch.title,
		Step:      s.id,
		Index:     e.p.Step + 1,
		Total:     len(ch.steps),
		Objective: s.objective,
		Messages:  append([]Message(nil), e.p.Messages...),
		HintsLeft: len(s.hints) - e.p.HintLevel,
		Complete:  e.p.Complete,

		Achievements: e.achievements(),
		Handbook:     e.handbookSummary(),
	}
	if st.Complete {
		st.Objective = ch.freePlay
		st.HintsLeft = 0
		st.Recap = ch.recap
		if e.p.Chapter+1 < len(e.chapters) {
			st.Next = e.chapters[e.p.Chapter+1].title
		}
	}
	e.smu.Lock()
	changed := !sameState(e.state, st)
	e.state = st
	ls := append([]func(State){}, e.listeners...)
	e.smu.Unlock()
	if changed {
		for _, f := range ls {
			f(st)
		}
	}
}

// sameState compares everything but the message texts: messages are only ever appended.
func sameState(a, b State) bool {
	return a.Chapter == b.Chapter && a.Step == b.Step && a.Index == b.Index && a.Total == b.Total &&
		a.Objective == b.Objective && a.HintsLeft == b.HintsLeft && a.Complete == b.Complete &&
		a.Next == b.Next && len(a.Messages) == len(b.Messages) && unlocked(a) == unlocked(b) &&
		a.Handbook == b.Handbook
}

func unlocked(s State) int {
	n := 0
	for _, a := range s.Achievements {
		if a.Unlocked {
			n++
		}
	}
	return n
}
