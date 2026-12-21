package story

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/NickSchmahl/drift/world-api/internal/world"
)

type memStore struct {
	mu   sync.Mutex
	meta map[string][]byte
}

func (m *memStore) SaveMeta(k string, v []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.meta[k] = v
	return nil
}

func (m *memStore) get(k string) []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.meta[k]
}

func setup(t *testing.T) (*world.World, *Engine, *memStore) {
	t.Helper()
	cfg := world.DefaultConfig(1)
	cfg.Hazards = world.HazardsStory
	w, err := world.New(cfg, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	st := &memStore{meta: map[string][]byte{}}
	e, err := New(w, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go e.Run(ctx)
	return w, e, st
}

func wantStep(t *testing.T, e *Engine, id string) {
	t.Helper()
	e.Sync()
	if s := e.State(); s.Step != id {
		t.Fatalf("Schritt %q erwartet, bin bei %q (%s)", id, s.Step, s.Objective)
	}
}

// runUntil advances the clock in small steps until cond holds, like the real clock does.
func runUntil(t *testing.T, w *world.World, e *Engine, cond func() bool) {
	t.Helper()
	for range 20000 {
		e.Sync()
		if cond() {
			return
		}
		w.Advance(10)
	}
	t.Fatal("Bedingung nie erreicht")
}

func TestChapterOneFromStartToEnd(t *testing.T) {
	w, e, st := setup(t)
	wantStep(t, e, "arrival")
	if !strings.Contains(e.State().Messages[0].Text, "MIRA") {
		t.Fatalf("Die Geschichte beginnt mit MIRA: %+v", e.State().Messages[0])
	}

	if err := e.Signal("unbekannt"); err == nil {
		t.Fatal("Unbekannte Signale müssen abgelehnt werden")
	}
	_ = e.Signal(factDeviceOpened)
	wantStep(t, e, "handover")

	e.Command(Command{Line: "ls", Exit: 0})
	e.Command(Command{Line: "cat uebergabe.md", Exit: 1})
	wantStep(t, e, "handover")
	e.Command(Command{Line: "cat UEBERGABE.md", Exit: 0})
	wantStep(t, e, "build_shield")
	if w.Sim().Warning != nil {
		t.Fatal("Warnung erst mit dem nächsten Tick")
	}

	// Notschild von Hand, wie die alte Crew.
	if _, err := w.Create(world.Object{Kind: world.KindShield, Name: "not", ModuleID: "mod-1", Strength: 40, Origin: world.OriginProvisional}); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "first_shower")
	runUntil(t, w, e, func() bool { return e.State().Step != "first_shower" })
	wantStep(t, e, "code_shield")
	if objs := w.List(world.KindShield); len(objs) != 0 {
		t.Fatalf("Der Notschild darf den ersten Schauer nicht überleben: %+v", objs)
	}

	// Ohne init scheitert plan; der passende Hinweis kommt zuerst.
	e.Command(Command{Line: "tofu plan", Exit: 1})
	if h := e.Hint(); !strings.Contains(h.Text, "tofu init") {
		t.Fatalf("Hinweis auf tofu init erwartet: %q", h.Text)
	}
	e.Command(Command{Line: "tofu init", Exit: 0})
	e.ToolError("energy_budget_exceeded")
	if h := e.Hint(); !strings.Contains(h.Text, "Energie") {
		t.Fatalf("Hinweis auf Energie erwartet: %q", h.Text)
	}
	e.Command(Command{Line: "tofu apply", Exit: 0})
	if h := e.Hint(); !strings.Contains(h.Text, "resource-Block") {
		t.Fatalf("Erste Stufe der gestuften Hinweise erwartet: %q", h.Text)
	}
	if left := e.State().HintsLeft; left != 2 {
		t.Fatalf("Noch 2 Hinweise erwartet, %d", left)
	}

	shield := world.Object{Kind: world.KindShield, Name: "habitat", ModuleID: "mod-1", Strength: 80}
	if _, err := w.Create(shield); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "second_shower")
	runUntil(t, w, e, func() bool { return e.State().Step != "second_shower" })
	wantStep(t, e, "reapply")
	if _, err := w.Create(shield); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "commit")

	if _, err := w.SetReconcile(true); err != nil {
		t.Fatalf("Nach dem Schritt commit ist der Abgleich freigegeben: %v", err)
	}
	if _, err := w.SetReconcile(false); err != nil {
		t.Fatal(err)
	}
	w.Heartbeat(world.RepoStatus{Clean: false, Commits: 1})
	wantStep(t, e, "commit")
	w.Heartbeat(world.RepoStatus{Clean: true, Commits: 2})
	wantStep(t, e, "reconcile")
	if _, err := w.SetReconcile(true); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "sleep")

	if err := w.Sleep(8); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "night")
	for w.Sim().Sleeping {
		w.Advance(2)
		if w.Snapshot().Reconcile.Pending {
			_, err := w.Create(shield)
			w.ReportReconcile(world.ReconcileRun{OK: err == nil, Added: 1})
		}
	}
	wantStep(t, e, "morning")
	if !strings.Contains(joined(e.State()), "neu gebaut") {
		t.Fatalf("Der Morgen erzählt vom Wiederaufbau:\n%s", joined(e.State()))
	}

	_ = e.Signal(factLogbookOpened)
	wantStep(t, e, "import_panel")
	if _, err := w.Adopt("sol-1"); err != nil {
		t.Fatal(err)
	}
	e.Sync()
	s := e.State()
	if len(s.Recap) == 0 {
		t.Error("abgeschlossenes Kapitel ohne Rückblick")
	}
	if !s.Complete || !strings.HasPrefix(s.Objective, "Freies Spiel") {
		t.Fatalf("Kapitel abgeschlossen erwartet: %+v", s)
	}
	if w.Sim().Hazards != world.HazardsRandom {
		t.Fatal("Nach Kapitel 1 kommen die Schauer frei")
	}

	// Fortschritt übersteht einen Neustart der Welt-API.
	e2, err := New(w, st, st.get(MetaKey))
	if err != nil {
		t.Fatal(err)
	}
	if got := e2.State(); !got.Complete || len(got.Messages) != len(s.Messages) {
		t.Fatalf("Gespeicherter Stand falsch: %+v", got)
	}
}

func TestNewGameRestartsStory(t *testing.T) {
	w, e, _ := setup(t)
	_ = e.Signal(factDeviceOpened)
	wantStep(t, e, "handover")
	if err := w.Reset(); err != nil {
		t.Fatal(err)
	}
	wantStep(t, e, "arrival")
	if n := len(e.State().Messages); n != 4 {
		t.Fatalf("Neues Spiel beginnt mit der Begrüßung, %d Nachrichten", n)
	}
}

func TestCommandFacts(t *testing.T) {
	cases := []struct {
		c    Command
		want string
	}{
		{Command{Line: "cat UEBERGABE.md", Exit: 0}, factReadHandover},
		{Command{Line: "less ./Uebergabe.md", Exit: 0}, factReadHandover},
		{Command{Line: "echo UEBERGABE", Exit: 0}, ""},
		{Command{Line: "tofu -chdir=. init -upgrade", Exit: 0}, factTofuInitOK},
		{Command{Line: "tofu init && tofu plan", Exit: 0}, factTofuInitOK + "," + factTofuPlanOK},
		{Command{Line: "tofu init && tofu apply", Exit: 1}, factTofuFailed},
		{Command{Line: "git add . && git commit -m x", Exit: 0}, factGitCommitOK},
		{Command{Line: "git commit", Exit: 1}, ""},
	}
	for _, c := range cases {
		if got := strings.Join(commandFacts(c.c), ","); got != c.want {
			t.Errorf("commandFacts(%q, %d) = %q, erwartet %q", c.c.Line, c.c.Exit, got, c.want)
		}
	}
}

func joined(s State) string {
	var b strings.Builder
	for _, m := range s.Messages {
		b.WriteString(m.Text + "\n")
	}
	return b.String()
}

func TestHintForHyphenType(t *testing.T) {
	_, e, _ := setup(t)
	cfg := map[string]string{"main.tf": "resource \"station-shield\" \"shield-1\" {\n  energy = \"100\"\n}\n"}
	e.Command(Command{Line: "tofu init", Exit: 1, Config: cfg})
	if h := e.Hint(); !strings.Contains(h.Text, "`station_shield`") || !strings.Contains(h.Text, "„station-shield“") {
		t.Errorf("Hinweis auf den Bindestrich erwartet: %s", h.Text)
	}
	e.Command(Command{Line: "tofu init", Exit: 0, Config: cfg})
	if h := e.Hint(); strings.Contains(h.Text, "Bindestrich") {
		t.Errorf("Nach einem erfolgreichen Befehl kein Bindestrich-Hinweis mehr: %s", h.Text)
	}
}
