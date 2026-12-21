package story

import (
	"strings"
	"testing"
)

func pages(e *Engine) map[string]HandbookPage {
	out := map[string]HandbookPage{}
	for _, g := range e.Handbook().Groups {
		for _, p := range g.Pages {
			out[p.ID] = p
		}
	}
	return out
}

func TestHandbookCatalog(t *testing.T) {
	ids := map[string]bool{}
	groups := map[string]bool{}
	for _, g := range handbookGroups {
		groups[g.id] = true
	}
	for _, p := range handbookPages {
		if ids[p.id] {
			t.Errorf("Seite %s doppelt", p.id)
		}
		ids[p.id] = true
		if !groups[p.group] {
			t.Errorf("Seite %s: unbekannte Gruppe %s", p.id, p.group)
		}
		if p.title == "" || p.question == "" || p.text == "" {
			t.Errorf("Seite %s: Titel, Frage oder Text fehlt", p.id)
		}
		if len(p.code) == 0 && p.call == nil {
			t.Errorf("Seite %s lässt sich nie freischalten", p.id)
		}
	}
}

const shieldCode = `resource "station_shield" "habitat" {
  module   = station_module.habitat.id
  strength = 80

  lifecycle {
    create_before_destroy = true
  }
}

moved {
  from = station_shield.old
  to   = station_shield.habitat
}
`

func TestHandbookUnlocks(t *testing.T) {
	_, e, _ := setup(t)
	config := map[string]string{"main.tf": shieldCode}

	e.Command(Command{Line: "tofu plan", Exit: 1, Config: config})
	if p := pages(e); p["plan"].Unlocked || p["moved"].Unlocked {
		t.Fatal("Ein gescheiterter Plan schaltet nichts frei")
	}
	if p := pages(e)["moved"]; p.Text != "" || p.Example != nil || p.Question == "" {
		t.Fatalf("Gesperrte Seite zeigt nur die Frage: %+v", p)
	}

	e.Command(Command{Line: "tofu validate", Exit: 0, Config: config})
	if p := pages(e); !p["validate"].Unlocked || p["moved"].Unlocked {
		t.Fatal("validate zählt als Befehl, aber nicht für den Code")
	}

	e.Command(Command{Line: "tofu plan -refresh-only", Exit: 0, Config: config})
	e.Command(Command{Line: "tofu apply -auto-approve", Exit: 0, Config: config})
	p := pages(e)
	for _, id := range []string{"plan", "apply", "resource", "reference", "create_before_destroy", "moved", "refresh_only"} {
		if !p[id].Unlocked {
			t.Errorf("Seite %s sollte freigeschaltet sein", id)
		}
	}
	if ex := p["moved"].Example; ex == nil || ex.File != "main.tf" || !strings.HasPrefix(ex.Code, "moved {") {
		t.Errorf("Beispiel aus dem eigenen Code: %+v", ex)
	}
	if ex := p["apply"].Example; ex == nil || ex.Code != "$ tofu apply -auto-approve" {
		t.Errorf("Beispiel für einen Befehl: %+v", ex)
	}
	a := achieved(e)
	for _, id := range []string{"read_first", "moved_no_demolition"} {
		if !a[id].Unlocked {
			t.Errorf("Erfolg %s sollte freigeschaltet sein", id)
		}
	}
	st := e.State().Handbook
	if st.Unlocked != len(e.p.Pages) || st.Total != len(handbookPages) || st.Latest == "" {
		t.Errorf("Zusammenfassung im Story-Stand: %+v", st)
	}
}

func TestHandbookCommands(t *testing.T) {
	_, e, _ := setup(t)
	for _, line := range []string{
		"tofu -chdir=station state mv a b",
		"tofu workspace select sim",
		"tofu fmt && tofu plan -out=plan.tfplan | tail -3",
		"tofu providers schema -json | jq .",
		"tofu taint station_shield.habitat",
		"tofu output -json",
	} {
		e.Command(Command{Line: line, Exit: 0})
	}
	p := pages(e)
	for _, id := range []string{"state_mv", "workspace", "fmt", "plan_out", "schema", "machine", "taint"} {
		if !p[id].Unlocked {
			t.Errorf("Seite %s sollte freigeschaltet sein", id)
		}
	}
	for _, id := range []string{"state_list", "state_rm", "test"} {
		if p[id].Unlocked {
			t.Errorf("Seite %s sollte gesperrt sein", id)
		}
	}
	a := achieved(e)
	for _, id := range []string{"by_hand", "rtfm", "old_hand"} {
		if !a[id].Unlocked {
			t.Errorf("Erfolg %s sollte freigeschaltet sein", id)
		}
	}
}

func TestHandbookTests(t *testing.T) {
	_, e, _ := setup(t)
	config := map[string]string{
		"main.tf": shieldCode,
		"tests/shield.tftest.hcl": `mock_provider "station" {}
run "zu_stark" {
  command = plan
  expect_failures = [var.strength]
}`,
	}
	e.Command(Command{Line: "tofu plan", Exit: 0, Config: config})
	if pages(e)["mock_provider"].Unlocked {
		t.Fatal("Testdateien zählen erst mit tofu test")
	}
	e.Command(Command{Line: "tofu test", Exit: 0, Config: config})
	p := pages(e)
	for _, id := range []string{"test", "mock_provider", "expect_failures"} {
		if !p[id].Unlocked {
			t.Errorf("Seite %s sollte freigeschaltet sein", id)
		}
	}
	a := achieved(e)
	if !a["tests_green"].Unlocked || !a["expected_red"].Unlocked {
		t.Error("Testerfolge fehlen")
	}
}
