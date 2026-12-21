"""Kapitel 1 bis 3 ohne Godot durchspielen: echte Konsole (TCP wie das Spiel) und echte Welt-API.

Prüft das Zusammenspiel von Story, Shell, tofu, git und MIRAs Abgleich-Schleife.
ACHTUNG: startet ein neues Spiel. Der alte Stand von ~/station landet in ~/archiv.

Aufruf (Stack muss laufen, z. B. per `docker compose up -d --build`):
    python3 shell/test_story.py
Andere Adresse der Welt-API: DRIFT_API_URL=http://... python3 shell/test_story.py
"""
import json
import os
import sys
import time
import urllib.request

from test_console import TOKEN, Console, check

API = os.environ.get("DRIFT_API_URL", "http://127.0.0.1:8080")

SHIELD_TF = """resource "station_shield" "habitat" {
  name     = "habitat"
  module   = "mod-1"
  strength = 80
}
"""

PANEL_TF = """resource "station_solar_array" "east" {
  name     = "east"
  module   = "mod-1"
  capacity = 50
}
"""


HABITAT_TF = """resource "station_module" "habitat" {
  name = "habitat"
  kind = "habitat"
}
"""

LAB_TF = """resource "station_module" "lab" {
  name   = "lab"
  kind   = "lab"
  parent = station_module.habitat.id
  port   = "east"
}
"""

LAB_PANELS_TF = """resource "station_solar_array" "lab" {
  count    = 4
  name     = "lab-${count.index}"
  module   = station_module.lab.id
  capacity = 15
}
"""

LAB_SHIELD_TF = """resource "station_shield" "lab" {
  name     = "lab"
  module   = station_module.lab.id
  strength = 80
}
"""


OUTPUT_TF = """output "lab_power" {
  value = sum(station_solar_array.lab[*].capacity)
}
"""


FERRY_TF = """provider "station" {
  alias    = "ferry"
  endpoint = "http://world-api:8080/ferry"
}

data "station_manifest" "ferry" {
  provider = station.ferry
}

output "passengers" {
  value = data.station_manifest.ferry.passengers
}
"""

DOCK_TF = """resource "station_module" "dock" {
  name   = "dock"
  kind   = "dock"
  parent = station_module.habitat.id
  port   = "south"
}

resource "station_airlock" "dock" {
  module = station_module.dock.id
%s}
"""

GUARD = """
  lifecycle {
    prevent_destroy = true
  }
"""

BERTHS_COUNT_TF = """resource "station_berth" "crew" {
  count    = length(data.station_manifest.ferry.passengers)
  name     = data.station_manifest.ferry.passengers[count.index]
  module   = station_module.habitat.id
  occupant = data.station_manifest.ferry.passengers[count.index]
}
"""

BERTHS_FOR_EACH_TF = """resource "station_berth" "crew" {
  for_each = toset(data.station_manifest.ferry.passengers)
  name     = each.key
  module   = station_module.habitat.id
  occupant = each.key
}

moved {
  from = station_berth.crew[0]
  to   = station_berth.crew["juno"]
}

moved {
  from = station_berth.crew[2]
  to   = station_berth.crew["tamsin"]
}

moved {
  from = station_berth.crew[3]
  to   = station_berth.crew["ilka"]
}
"""

MK2_TF = """resource "station_shield" "habitat" {
  name     = "habitat"
  module   = "mod-1"
  strength = 80
  model    = "mk2"
%s
  lifecycle {
    create_before_destroy = true
  }
}
"""

POWER_TF = """locals {
  # Beim Tausch ziehen alter und neuer Schild gleichzeitig.
  swap_draw = provider::station::power_for("mk1", 80) + provider::station::power_for("mk2", 80)
}

resource "station_solar_array" "spare" {
  name     = "spare"
  module   = station_module.habitat.id
  capacity = 60
}

output "swap_draw" {
  value = local.swap_draw
}
"""


def api(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(API + path, data=data, method=method, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=30) as r:
        raw = r.read()
        return json.loads(raw) if raw else None


def step():
    return api("GET", "/v1/story")["step"]


def unlocked(achievement):
    return any(a["id"] == achievement and a["unlocked"] for a in api("GET", "/v1/story")["achievements"])


def wait_for(name, cond, timeout=60):
    deadline = time.time() + timeout
    while time.time() < deadline:
        if cond():
            return True
        time.sleep(0.3)
    return check(name, False, "Zeitlimit")


def wait_step(want, timeout=60):
    ok = wait_for("Schritt " + want, lambda: step() == want, timeout)
    if ok:
        check("Schritt " + want, True)
    return ok


def write_file(con, name, content):
    # Heredoc mit Anführungszeichen: die Shell ersetzt nichts darin. Das Ende muss allein in einer
    # Zeile stehen; run() hängt seinen Marker deshalb an ein eigenes echo dahinter.
    con.run("cat > %s <<'EOF'\n%sEOF\necho %s geschrieben" % (name, content, name), timeout=10)


def main():
    results = []
    api("POST", "/v1/game/new")
    api("POST", "/v1/sim", {"speed": 600})
    time.sleep(3)  # der Abgleich sieht das neue Spiel am Herzschlag und legt ~/station neu an

    con = Console()
    con.send("DRIFT %s 120 40\n" % TOKEN)
    con.read_until(rb"\$ ", timeout=15)
    con.run("cd ~/station && pwd")
    results.append(check("neue Station mit einem Commit", con.run("git log --oneline | wc -l").strip() == "1"))

    # Eine Pipe meldet wie pipefail: tofu scheitert ohne init, tail nicht. Kein grüner Plan.
    # Roh senden: run() hängt ein printf an, dann zählte der Exit-Status des printf. Das folgende
    # run() wartet, bis die Zeile durch ist.
    con.send("tofu plan -no-color 2>&1 | tail -1\r")
    con.run("echo ok", timeout=60)
    time.sleep(1)
    results.append(check("gescheiterte Pipe ist kein grüner Plan", not unlocked("first_plan")))

    api("POST", "/v1/story/signal", {"name": "device_opened"})
    results.append(wait_step("handover"))
    out = con.run("cat UEBERGABE.md")
    results.append(check("Übergabenotiz lesbar", "Jara Okafor" in out))
    results.append(wait_step("build_shield"))

    api("POST", "/v1/shields", {"name": "notschild", "module_id": "mod-1", "strength": 40, "origin": "provisional"})
    results.append(wait_step("first_shower"))
    results.append(wait_step("code_shield", timeout=90))

    out = con.run("mira hint")
    results.append(check("mira hint antwortet", out.startswith("MIRA:"), out[:60]))
    write_file(con, "schild.tf", SHIELD_TF)
    con.run("tofu init -no-color | tail -1", timeout=60)
    out = con.run("tofu apply -auto-approve -no-color | tail -1", timeout=60)
    results.append(check("tofu apply baut den Schild", "1 added" in out, out.strip()))
    results.append(wait_step("second_shower"))
    results.append(wait_step("reapply", timeout=90))
    con.run("tofu apply -auto-approve -no-color | tail -1", timeout=60)
    results.append(wait_step("commit"))

    out = con.run("mira reconcile on")
    results.append(check("Abgleich vor dem Commit gesperrt? Nein, freigegeben", "ist an" in out, out.strip()))
    con.run("mira reconcile off")
    con.run("git add schild.tf && git commit -q -m 'Schild als Code' && git log --oneline | head -1")
    results.append(wait_step("reconcile"))
    con.run("mira reconcile on")
    results.append(wait_step("sleep"))
    out = con.run("mira status")
    results.append(check("mira status zeigt Abgleich an", "Abgleich: an" in out, out.replace("\n", " | ")[:120]))

    api("POST", "/v1/sim/sleep", {"hours": 8})
    results.append(wait_step("night"))
    results.append(wait_step("morning", timeout=180))
    morning = [e for e in api("GET", "/v1/logbook?limit=1000") if e["type"] == "morning_report"][-1]
    print("        " + morning["message"])
    results.append(check("MIRA hat nachts neu gebaut", morning["data"].get("rebuilt", 0) > 0))
    results.append(check("Panel hat die Nacht überlebt", any(o["id"] == "sol-1" for o in api("GET", "/v1/station")["objects"])))
    out = con.run("mira log 400 | grep -c 'Apply complete! Resources: [1-9]'")
    results.append(check("mira log zeigt echte tofu-Ausgabe", int(out.strip() or 0) > 0, out.strip()))

    api("POST", "/v1/story/signal", {"name": "logbook_opened"})
    results.append(wait_step("import_panel"))
    write_file(con, "panel.tf", PANEL_TF)
    out = con.run("tofu import -no-color station_solar_array.east sol-1 | grep -m1 'Import successful'", timeout=60)
    results.append(check("tofu import übernimmt das Panel", "Import successful" in out, out.strip()))
    results.append(wait_for("Kapitel abgeschlossen", lambda: api("GET", "/v1/story")["complete"]))
    results.append(check("Freies Spiel: Schauer jederzeit", api("GET", "/v1/sim")["hazards"] == "random"))
    results.append(check("Kapitel 2 wird angeboten", api("GET", "/v1/story").get("next") == "Kapitel 2 · Das Labor"))

    # --- Kapitel 2: Das Labor ---
    api("POST", "/v1/sim", {"speed": 30})
    con.run("git add panel.tf && git commit -q -m 'Panel übernommen' && git log --oneline | head -1")
    api("POST", "/v1/story/signal", {"name": "next_chapter"})
    results.append(wait_step("import_habitat"))
    results.append(check("Kapitel 2: tagsüber nur geplante Schauer", api("GET", "/v1/sim")["hazards"] == "story"))
    write_file(con, "habitat.tf", HABITAT_TF)
    out = con.run("tofu import -no-color station_module.habitat mod-1 | grep -m1 'Import successful'", timeout=60)
    results.append(check("tofu import übernimmt das Habitat", "Import successful" in out, out.strip()))
    out = con.run("tofu plan -no-color | tail -3", timeout=60)
    results.append(check("nach dem Import keine Änderung", "No changes" in out, out.strip()[-120:]))
    results.append(wait_step("dock_lab"))

    write_file(con, "labor.tf", LAB_TF)
    out = con.run("tofu apply -auto-approve -no-color | tail -1", timeout=60)
    results.append(check("Labor per Referenz angedockt", "1 added" in out, out.strip()))
    results.append(wait_step("lab_panels"))

    con.run("cat >> labor.tf <<'EOF'\n%sEOF\necho ok" % LAB_SHIELD_TF, timeout=10)
    out = con.run("tofu apply -auto-approve -no-color 2>&1 | grep -m1 -i 'energie'", timeout=60)
    results.append(check("Schild ohne Panels: Energie reicht nicht", "Energie" in out, out.strip()[:100]))
    con.run("head -n 6 labor.tf > labor.tmp && mv labor.tmp labor.tf && echo ok")
    write_file(con, "panels.tf", LAB_PANELS_TF)
    out = con.run("tofu apply -auto-approve -no-color | tail -1", timeout=60)
    results.append(check("count baut vier Panels", "4 added" in out, out.strip()))
    results.append(wait_step("lab_shield"))
    con.run("cat >> labor.tf <<'EOF'\n%sEOF\necho ok" % LAB_SHIELD_TF, timeout=10)
    out = con.run("tofu apply -auto-approve -no-color | tail -1", timeout=60)
    results.append(check("Schild am Labor", "1 added" in out, out.strip()))
    results.append(wait_step("lab_power"))
    write_file(con, "outputs.tf", OUTPUT_TF)
    out = con.run("tofu apply -auto-approve -no-color | tail -3", timeout=60)
    results.append(check("output rechnet die Laborpanels zusammen", "lab_power = 60" in out, out.strip()))
    results.append(wait_step("shield_order"))
    con.run("sed -i 's/  strength = 80/  strength = 80\\n  depends_on = [station_solar_array.lab]/' labor.tf && echo ok")
    out = con.run("tofu apply -auto-approve -no-color | grep -E 'Apply complete|No changes'", timeout=60)
    results.append(check("depends_on ändert nichts an der Station", "0 added" in out or "No changes" in out, out.strip()))
    results.append(wait_step("commit_lab"))
    book = api("GET", "/v1/handbook")
    seen = {p["id"] for g in book["groups"] for p in g["pages"] if p["unlocked"]}
    results.append(check("Feldhandbuch: output, depends_on, Splat, sum",
                         {"output", "depends_on", "splat", "functions"} <= seen, " ".join(sorted(seen))))

    con.run("git add . && git commit -q -m 'Labor mit Panels und Schild' && git log --oneline | head -1")
    results.append(wait_step("state_list"))
    con.run("tofu plan -no-color | tail -1", timeout=60)
    results.append(wait_for("grüner Plan als Erfolg", lambda: unlocked("first_plan"), timeout=10))
    results.append(check("Erfolge: Redundanz und erster Commit", unlocked("redundant") and unlocked("first_commit")))
    out = con.run("tofu state list")
    results.append(check("state list zeigt die Panels als Liste", "station_solar_array.lab[3]" in out, out.replace("\n", " ")[:160]))
    results.append(wait_step("lab_shower"))

    api("POST", "/v1/sim", {"speed": 600})
    results.append(wait_for("Kapitel 2 abgeschlossen", lambda: api("GET", "/v1/story")["complete"], timeout=180))
    objects = api("GET", "/v1/station")["objects"]
    shields = [o for o in objects if o["kind"] == "shield"]
    results.append(check("nach dem Schauer stehen beide Schilde", len(shields) == 2, str([o["name"] for o in shields])))
    out = con.run("mira log 400 | grep -c 'Apply complete! Resources: [1-9]'")
    results.append(check("MIRA hat im Schauer angewendet", int(out.strip() or 0) > 1, out.strip()))
    panels = [o for o in objects if o["kind"] == "solar_array" and o["name"].startswith("lab")]
    results.append(check("die vier Laborpanels stehen wieder", len(panels) == 4, str(len(panels))))
    lost = [e for e in api("GET", "/v1/logbook?limit=1000") if e["type"] == "destroyed" and "lab-" in e["message"]]
    results.append(check("der Schauer hat die Laborpanels zerstört", len(lost) >= 4, str(len(lost))))

    # --- Kapitel 3: Die Fähre ---
    api("POST", "/v1/sim", {"speed": 30})
    results.append(check("Kapitel 3 wird angeboten", api("GET", "/v1/story").get("next") == "Kapitel 3 · Die Fähre"))
    api("POST", "/v1/story/signal", {"name": "next_chapter"})
    results.append(wait_step("ferry_contact"))
    out = con.run("curl -s http://world-api:8080/v1/manifest | jq -r .error.summary")
    results.append(check("die Station verweist auf die Fähre", "keine Passagierliste" in out, out.strip()))
    write_file(con, "faehre.tf", FERRY_TF)
    out = con.run("tofu apply -auto-approve -no-color | tail -8", timeout=60)
    results.append(check("Passagierliste über den zweiten Provider", '"oskar"' in out, out.strip()[-160:]))
    results.append(wait_step("dock"))

    write_file(con, "dock.tf", DOCK_TF % "")
    out = con.run("tofu apply -auto-approve -no-color | grep 'Apply complete'", timeout=60)
    results.append(check("Dock und Schleuse gebaut", "2 added" in out, out.strip()))
    results.append(wait_step("airlock_guard"))
    write_file(con, "dock.tf", DOCK_TF % GUARD)
    out = con.run("tofu apply -auto-approve -no-color | grep -E 'Apply complete|No changes'", timeout=60)
    results.append(check("prevent_destroy ändert nichts an der Station", "No changes" in out or "0 added" in out, out.strip()))
    results.append(wait_step("berths"))
    out = con.run("tofu plan -destroy -no-color 2>&1 | grep -m1 -o 'cannot be destroyed'", timeout=60)
    results.append(check("prevent_destroy hält tofu destroy auf", "cannot be destroyed" in out, out.strip()))

    write_file(con, "kojen.tf", BERTHS_COUNT_TF)
    out = con.run("tofu apply -auto-approve -no-color | grep 'Apply complete'", timeout=60)
    results.append(check("vier Kojen mit count", "4 added" in out, out.strip()))
    results.append(wait_step("one_leaves"))
    ferry = api("GET", "/v1/station")["ferry"]
    results.append(check("angedockt, Oskar wieder an Bord", ferry["docked"] and "oskar" not in ferry["passengers"], str(ferry)))
    out = con.run("tofu plan -no-color | grep -E 'must be replaced|will be destroyed|Plan:'", timeout=60)
    results.append(check("count: Kojen rücken auf", "must be replaced" in out, out.strip().replace("\n", " | ")[:200]))
    # Roh senden, damit die Shell den echten Exit-Status von tofu meldet (run() hängt printf an).
    con.send("tofu apply -auto-approve -no-color > ~/kojen.log 2>&1\r")
    con.run("echo ok", timeout=60)
    out = con.run("grep -m2 -E 'Koje belegt|Hat schon eine Koje' ~/kojen.log")
    results.append(check("nach dem gescheiterten apply bleibt der Schritt", step() == "one_leaves", step()))
    results.append(check("die Station lehnt den Abriss belegter Kojen ab", "Koje" in out, out.strip()))
    hint = api("POST", "/v1/story/hint")["text"]
    results.append(check("MIRA erklärt das Aufrücken", "count" in hint, hint[:120]))
    write_file(con, "kojen.tf", BERTHS_FOR_EACH_TF)
    out = con.run("tofu plan -no-color | grep -E 'has moved to|Plan:'", timeout=60)
    results.append(check("moved: Kojen ziehen um, nur Oskars fällt weg", "has moved to" in out, out.strip().replace("\n", " | ")[:240]))
    out = con.run("tofu apply -auto-approve -no-color | grep 'Apply complete'", timeout=60)
    results.append(check("nach dem Umbau keine belegte Koje angefasst", "Apply complete" in out, out.strip()))
    results.append(wait_step("mk2_swap"))
    berths = sorted(o["occupant"] for o in api("GET", "/v1/station")["objects"] if o["kind"] == "berth")
    results.append(check("Juno, Tamsin und Ilka in ihren Kojen", berths == ["ilka", "juno", "tamsin"], str(berths)))
    results.append(check("kein „Einer bleibt an Bord“ nach der count-Falle", not unlocked("one_aboard")))

    write_file(con, "schild.tf", MK2_TF % "")
    out = con.run("tofu apply -auto-approve -no-color 2>&1 | grep -m1 -o 'Energiebudget überschritten'", timeout=60)
    results.append(check("beim Tausch reicht die Energie nicht", "Energie" in out, out.strip()))
    write_file(con, "strom.tf", POWER_TF)
    write_file(con, "schild.tf", MK2_TF % "  depends_on = [station_solar_array.spare]\n")
    out = con.run("tofu apply -auto-approve -no-color | grep --color=never -E 'Apply complete|swap_draw'", timeout=120)
    results.append(check("Mk2 per create_before_destroy, power_for rechnet", "swap_draw = 100" in out and "1 destroyed" in out,
                         out.strip().replace("\n", " | ")))
    results.append(wait_for("Kapitel 3 abgeschlossen", lambda: api("GET", "/v1/story")["complete"], timeout=60))
    dust = [e for e in api("GET", "/v1/logbook?limit=1000") if e["type"] == "hit" and (e.get("data") or {}).get("dust")]
    results.append(check("kein Staubtreffer", not dust, str(len(dust))))
    results.append(check("Erfolg „Lückenlos“", unlocked("gapless")))
    book = api("GET", "/v1/handbook")
    seen = {p["id"] for g in book["groups"] for p in g["pages"] if p["unlocked"]}
    want = {"alias", "data", "for_each", "moved", "prevent_destroy", "create_before_destroy", "locals", "provider_function"}
    results.append(check("Feldhandbuch: Seiten aus Kapitel 3", want <= seen, " ".join(sorted(want - seen))))

    api("POST", "/v1/sim", {"speed": 30})
    failed = results.count(False)
    print("\n%d von %d Prüfungen bestanden." % (len(results) - failed, len(results)))
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
