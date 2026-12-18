package story

import (
	"testing"

	"github.com/NickSchmahl/drift/world-api/internal/world"
)

func achieved(e *Engine) map[string]Achievement {
	e.Sync()
	out := map[string]Achievement{}
	for _, a := range e.State().Achievements {
		out[a.ID] = a
	}
	return out
}

func TestAchievements(t *testing.T) {
	w, e, _ := setup(t)
	a := achieved(e)
	if len(a) != len(achievementDefs) {
		t.Fatalf("Alle Erfolge werden gelistet: %d", len(a))
	}
	if a["first_plan"].Unlocked {
		t.Fatal("Zu Beginn ist nichts freigeschaltet")
	}
	if b := a["behind_scenes"]; b.Title != "???" {
		t.Fatalf("Versteckte Erfolge zeigen ihren Namen erst danach: %+v", b)
	}

	e.Command(Command{Line: "tofu plan", Exit: 1})
	if achieved(e)["first_plan"].Unlocked {
		t.Fatal("Ein fehlgeschlagener Plan zählt nicht")
	}
	e.Command(Command{Line: "tofu init && tofu plan", Exit: 0})
	e.Command(Command{Line: "cat $(which mira-reconciler)", Exit: 0})
	if _, err := w.Create(world.Object{Kind: world.KindShield, Name: "habitat", ModuleID: habitat, Strength: 80}); err != nil {
		t.Fatal(err)
	}
	for range tinkererMin {
		if _, err := w.Repair(panel); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{habitat, panel} {
		if _, err := w.Adopt(id); err != nil {
			t.Fatal(err)
		}
	}
	a = achieved(e)
	for _, id := range []string{"first_plan", "behind_scenes", "first_code", "tinkerer", "archaeologist"} {
		if !a[id].Unlocked {
			t.Errorf("%s sollte freigeschaltet sein", id)
		}
	}
	if a["behind_scenes"].Title == "???" {
		t.Error("Freigeschaltet zeigt der versteckte Erfolg seinen Namen")
	}
	if a["janitor"].Unlocked {
		t.Error("Hausmeisterin braucht mindestens fünf Teile")
	}
}

func TestMorningLost(t *testing.T) {
	if morningLost(map[string]any{"destroyed": []string{"a", "b"}}) != 2 ||
		morningLost(map[string]any{"destroyed": []any{"a"}}) != 1 ||
		morningLost(map[string]any{}) != 0 {
		t.Fatal("morningLost zählt falsch")
	}
}
