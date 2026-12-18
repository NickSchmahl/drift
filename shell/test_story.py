"""Kapitel 1 ohne Godot durchspielen: echte Konsole (TCP wie das Spiel) und echte Welt-API.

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


def api(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(API + path, data=data, method=method, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=30) as r:
        raw = r.read()
        return json.loads(raw) if raw else None


def step():
    return api("GET", "/v1/story")["step"]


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
    out = con.run("mira log | grep -c 'Apply complete'")
    results.append(check("mira log zeigt echte tofu-Ausgabe", int(out.strip() or 0) > 0, out.strip()))

    api("POST", "/v1/story/signal", {"name": "logbook_opened"})
    results.append(wait_step("import_panel"))
    write_file(con, "panel.tf", PANEL_TF)
    out = con.run("tofu import -no-color station_solar_array.east sol-1 | grep -m1 'Import successful'", timeout=60)
    results.append(check("tofu import übernimmt das Panel", "Import successful" in out, out.strip()))
    results.append(wait_for("Kapitel abgeschlossen", lambda: api("GET", "/v1/story")["complete"]))
    results.append(check("Freies Spiel: Schauer jederzeit", api("GET", "/v1/sim")["hazards"] == "random"))

    api("POST", "/v1/sim", {"speed": 30})
    failed = results.count(False)
    print("\n%d von %d Prüfungen bestanden." % (len(results) - failed, len(results)))
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
