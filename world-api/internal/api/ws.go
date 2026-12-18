package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/NickSchmahl/drift/world-api/internal/story"
	"github.com/NickSchmahl/drift/world-api/internal/world"
)

// Messages to the client, one JSON object per WebSocket text message:
//
//	{"type": "snapshot", "state": Snapshot}   on connect and at most every snapshotInterval while things change
//	{"type": "log", "entry": LogEntry}        for every new logbook entry, immediately and in order
//	{"type": "story", "story": story.State}   on connect and whenever the story changes
//	{"type": "reset"}                         a new game started: forget the old logbook
type message struct {
	Type  string          `json:"type"`
	State *world.Snapshot `json:"state,omitempty"`
	Entry *world.LogEntry `json:"entry,omitempty"`
	Story *story.State    `json:"story,omitempty"`
}

const (
	snapshotInterval = 100 * time.Millisecond
	clientBuffer     = 256
	writeTimeout     = 5 * time.Second
)

type hub struct {
	world   *world.World
	story   *story.Engine
	mu      sync.Mutex
	clients map[*client]bool
	dirty   bool
}

type client struct {
	out  chan []byte
	once sync.Once
	gone chan struct{}
}

func (c *client) close() { c.once.Do(func() { close(c.gone) }) }

func newHub(w *world.World, st *story.Engine) *hub {
	h := &hub{world: w, story: st, clients: map[*client]bool{}}
	go h.loop()
	return h
}

// publish is called by the world after each change. It must not block.
func (h *hub) publish(u world.Update) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if u.Reset {
		b, _ := json.Marshal(message{Type: "reset"})
		h.sendLocked(b)
	}
	if u.State {
		h.dirty = true
	}
	for i := range u.Logs {
		b, _ := json.Marshal(message{Type: "log", Entry: &u.Logs[i]})
		h.sendLocked(b)
	}
}

// publishStory is called by the story after each change.
func (h *hub) publishStory(st story.State) {
	b, _ := json.Marshal(message{Type: "story", Story: &st})
	h.mu.Lock()
	defer h.mu.Unlock()
	h.sendLocked(b)
}

// sendLocked queues a message for every client. Clients that cannot keep up are dropped.
func (h *hub) sendLocked(b []byte) {
	for c := range h.clients {
		select {
		case c.out <- b:
		default:
			delete(h.clients, c)
			c.close()
		}
	}
}

// loop sends a fresh snapshot when the state changed, throttled.
func (h *hub) loop() {
	t := time.NewTicker(snapshotInterval)
	defer t.Stop()
	for range t.C {
		h.mu.Lock()
		send := h.dirty && len(h.clients) > 0
		h.dirty = false
		h.mu.Unlock()
		if !send {
			continue
		}
		b := h.snapshotMessage()
		h.mu.Lock()
		h.sendLocked(b)
		h.mu.Unlock()
	}
}

func (h *hub) snapshotMessage() []byte {
	snap := h.world.Snapshot()
	b, _ := json.Marshal(message{Type: "snapshot", State: &snap})
	return b
}

func (h *hub) serve(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx := conn.CloseRead(r.Context()) // the client only listens

	c := &client{out: make(chan []byte, clientBuffer), gone: make(chan struct{})}
	c.out <- h.snapshotMessage()
	st := h.story.State()
	c.out <- mustJSON(message{Type: "story", Story: &st})
	h.mu.Lock()
	h.clients[c] = true
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, c)
		h.mu.Unlock()
		c.close()
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.gone:
			conn.Close(websocket.StatusPolicyViolation, "zu langsam")
			return
		case b := <-c.out:
			wctx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Write(wctx, websocket.MessageText, b)
			cancel()
			if err != nil {
				log.Printf("websocket: %v", err)
				return
			}
		}
	}
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
