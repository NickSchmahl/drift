#!/usr/bin/env bash
# Ende-zu-Ende-Test des Providers mit echtem tofu gegen eine echte Welt-API.
# Braucht go und tofu. Läuft ohne Netz: der Provider kommt aus einem lokalen Mirror.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
version=0.1.0
work="$(mktemp -d)"
port=18081
api="http://127.0.0.1:$port"
trap 'kill $(jobs -p) 2>/dev/null || true; rm -rf "$work"' EXIT

step() { printf '\n\033[1m== %s\033[0m\n' "$*"; }
fail() { printf '\033[31mFEHLER: %s\033[0m\n' "$*"; exit 1; }
jget() { curl -fsS "$api$1" | python3 -c "import sys,json; d=json.load(sys.stdin); print(eval(sys.argv[1]))" "$2"; }

step "Bauen"
mirror="$work/mirror/registry.opentofu.org/drift/station/$version/linux_$(go env GOARCH)"
mkdir -p "$mirror"
(cd "$root/provider" && go build -ldflags "-X main.version=$version" -o "$mirror/terraform-provider-station_v$version" .)
(cd "$root/world-api" && go build -o "$work/world-api" ./cmd/world-api)

step "Welt-API starten (Uhr angehalten)"
DRIFT_DEV=1 DRIFT_DB="$work/drift.db" DRIFT_ADDR="127.0.0.1:$port" DRIFT_SEED=1 "$work/world-api" >"$work/world.log" 2>&1 &
for _ in $(seq 50); do curl -fsS "$api/healthz" >/dev/null 2>&1 && break; sleep 0.1; done
curl -fsS -X POST "$api/v1/sim" -d '{"paused":true}' >/dev/null

cat >"$work/tofurc" <<RC
provider_installation {
  filesystem_mirror {
    path    = "$work/mirror"
    include = ["registry.opentofu.org/drift/*"]
  }
  direct {
    exclude = ["registry.opentofu.org/drift/*"]
  }
}
RC
export TF_CLI_CONFIG_FILE="$work/tofurc" DRIFT_API="$api" TF_IN_AUTOMATION=1
mkdir "$work/station" && cp "$root/provider/e2e/main.tf" "$work/station/"
cd "$work/station"

step "tofu init"
tofu init -input=false -no-color >/dev/null
grep -q 'registry.opentofu.org/drift/station' .terraform.lock.hcl || fail "Lockfile ohne Provider"

step "Bestand importieren"
tofu import -no-color station_module.habitat mod-1 | grep -q "Import successful" || fail "Import Habitat"
tofu import -no-color station_solar_array.east sol-1 | grep -q "Import successful" || fail "Import Panel"
[ "$(jget /v1/modules/mod-1 'd["origin"]')" = declared ] || fail "Habitat nach Import nicht deklariert"
out=$(tofu import -no-color station_shield.habitat mod-1 2>&1 || true); echo "$out" | grep -q "Nichts zu importieren" || { echo "$out"; fail "Import mit falscher Art nicht abgelehnt"; }

step "Schild bauen"
tofu apply -auto-approve -input=false -no-color >"$work/apply1.log" || { cat "$work/apply1.log"; fail "apply"; }
grep -q "1 added, 0 changed, 0 destroyed" "$work/apply1.log" || { cat "$work/apply1.log"; fail "Habitat und Panel sollten unverändert bleiben"; }
[ "$(jget /v1/shields/shd-1 'd["origin"]')" = declared ] || fail "Schild fehlt in der Welt"
tofu plan -detailed-exitcode -input=false -no-color >/dev/null || fail "Plan nach apply nicht leer"
echo "Plan leer: erster grüner Plan."

step "Energiebudget überschreiten"
if tofu apply -auto-approve -input=false -no-color -var extra_shield=true >"$work/apply2.log" 2>&1; then
  fail "zweiter Schild hätte abgelehnt werden müssen"
fi
grep -q "Energiebudget überschritten" "$work/apply2.log" || { cat "$work/apply2.log"; fail "Diagnose fehlt"; }
grep -q 'strength = 40' "$work/apply2.log" || { cat "$work/apply2.log"; fail "Diagnose zeigt nicht auf strength"; }
sed -n '/Error:/,$p' "$work/apply2.log" | head -12

step "Eine Nacht schlafen"
curl -fsS -X POST "$api/v1/sim/sleep" -d '{"hours":8}' >/dev/null
for _ in $(seq 60); do
  [ "$(jget /v1/sim 'd["sleeping"]')" = False ] && break
  sleep 1
done
curl -fsS "$api/v1/logbook?limit=500" | python3 -c '
import sys, json
for e in json.load(sys.stdin):
    if e["type"] in ("destroyed", "morning_report"):
        print("  %5.0f min  %s" % (e["station_time"] / 60, e["message"]))'

step "Drift erkennen"
set +e
tofu plan -detailed-exitcode -input=false -no-color >"$work/plan.log" 2>&1
code=$?
set -e
[ $code -eq 2 ] || { cat "$work/plan.log"; fail "Plan sollte Änderungen zeigen (Exit 2), war $code"; }
grep -q "station_shield.habitat will be created" "$work/plan.log" || { cat "$work/plan.log"; fail "Schild sollte neu gebaut werden"; }
grep -E "will be created|Plan:" "$work/plan.log"

step "Wiederaufbau"
tofu apply -auto-approve -input=false -no-color >"$work/apply3.log" || { cat "$work/apply3.log"; fail "apply"; }
[ "$(tofu output -json shield | python3 -c 'import sys,json; print(json.load(sys.stdin)["status"])')" = online ] || fail "Schild nach Wiederaufbau nicht online"
tofu plan -detailed-exitcode -input=false -no-color >/dev/null || fail "Plan nach Wiederaufbau nicht leer"
echo "Station wiederhergestellt."

step "Abbauen"
tofu destroy -auto-approve -input=false -no-color >"$work/destroy.log" 2>&1 || { cat "$work/destroy.log"; fail "destroy"; }
[ "$(jget /v1/objects 'len(d)')" = 0 ] || fail "nach destroy noch Objekte in der Welt"
step "Fähre: Passagierliste über einen zweiten Provider"
dev() { curl -fsS -X POST "$api/v1/dev/ferry" -d "$1" >/dev/null; }
mkdir "$work/ferry" && cp "$root/provider/e2e/ferry/main.tf" "$work/ferry/"
cd "$work/ferry"
tofu init -input=false -no-color >/dev/null
out=$(tofu plan -input=false -no-color -var api="$api" 2>&1 || true)
echo "$out" | grep -q "Funkstille" || { echo "$out"; fail "Ohne Fähre sollte das Bordsystem schweigen"; }
dev '{"action":"arrive","passengers":["juno","oskar","tamsin","ilka"]}'
tofu apply -auto-approve -input=false -no-color -var api="$api" >"$work/ferry1.log" || { cat "$work/ferry1.log"; fail "apply Fähre"; }
[ "$(tofu output -json passengers)" = '["juno","oskar","tamsin","ilka"]' ] || fail "Passagierliste falsch"
[ "$(tofu output -raw swap_draw)" = 100 ] || fail "power_for rechnet falsch"
[ "$(jget /v1/berths 'len(d)')" = 4 ] || fail "4 Kojen erwartet"
out=$(curl -sS "$api/v1/manifest"); echo "$out" | grep -q "/ferry" || { echo "$out"; fail "Station sollte auf die Fähre verweisen"; }
echo "Vier Kojen aus der Liste der Fähre."

step "Andocken, einer fliegt zurück"
dev '{"action":"dock"}'
[ "$(jget /v1/berths 'all(b["occupied"] for b in d)')" = True ] || fail "Nicht alle eingezogen"
dev '{"action":"board","name":"oskar"}'
tofu apply -auto-approve -input=false -no-color -var api="$api" >"$work/ferry2.log" || { cat "$work/ferry2.log"; fail "apply nach Oskar"; }
grep -q "0 added, 0 changed, 1 destroyed" "$work/ferry2.log" || { cat "$work/ferry2.log"; fail "Nur Oskars Koje sollte weg"; }
[ "$(jget /v1/berths 'sorted(b["occupant"] for b in d)')" = "['ilka', 'juno', 'tamsin']" ] || fail "Falsche Kojen übrig"
echo "for_each: nur Oskars Koje abgebaut."

step "Schild auf Mk2 tauschen, ohne Lücke"
curl -fsS -X POST "$api/v1/sim" -d '{"paused":false,"speed":60}' >/dev/null
dev '{"action":"dust_on"}'
tofu apply -auto-approve -input=false -no-color -var api="$api" -var shield_model=mk2 >"$work/ferry3.log" || { cat "$work/ferry3.log"; fail "apply Mk2"; }
grep -q "1 added, 0 changed, 1 destroyed" "$work/ferry3.log" || { cat "$work/ferry3.log"; fail "Schild sollte ersetzt werden"; }
[ "$(tofu output -json shield | python3 -c 'import sys,json; d=json.load(sys.stdin); print(d["model"], d["status"])')" = "mk2 online" ] || fail "Mk2 nicht online"
sleep 2
hits=$(curl -fsS -X POST "$api/v1/dev/ferry" -d '{"action":"dust_off"}' | python3 -c 'import sys,json; print(json.load(sys.stdin)["dust_hits"])')
[ "$hits" = 0 ] || fail "Staubtreffer trotz create_before_destroy: $hits"
curl -fsS -X POST "$api/v1/sim" -d '{"paused":true}' >/dev/null
echo "create_before_destroy: neuer Schild lief an, bevor der alte ging. Keine Staubtreffer."

step "Abbauen nach dem Ablegen"
out=$(tofu destroy -auto-approve -input=false -no-color -var api="$api" 2>&1 || true)
echo "$out" | grep -q "Koje belegt" || { echo "$out"; fail "Belegte Kojen dürfen nicht weg"; }
for n in juno tamsin ilka; do dev "{\"action\":\"board\",\"name\":\"$n\"}"; done
dev '{"action":"leave"}'
dev '{"action":"arrive","passengers":[]}'
tofu destroy -auto-approve -input=false -no-color -var api="$api" >"$work/ferry4.log" 2>&1 || { cat "$work/ferry4.log"; fail "destroy"; }
[ "$(jget /v1/objects 'len(d)')" = 0 ] || fail "nach destroy noch Objekte in der Welt"

printf '\n\033[32mAlle Schritte bestanden.\033[0m\n'
