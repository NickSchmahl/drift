class_name Controls
extends RefCounted
## Tastenbelegung an einer Stelle: Aktionen fürs InputMap und ihre Namen für Texte.
##
## Story-Texte der Welt-API enthalten Platzhalter wie {key:use}. fill() ersetzt sie durch
## die Tasten dieses Rechners, so wie `mira` in der Shell. Das Gerät (F1, Cmd+T) und die
## Bewegung (WASD) prüfen Device und Player selbst; hier stehen sie nur für die Texte.

## Aktion -> physische Taste. Physisch, damit die Lage auf jeder Tastaturbelegung gleich ist.
const ACTIONS := {
	"interact": KEY_E,
	"build": KEY_B,
	"hint": KEY_H,
	"logbook": KEY_L,
	"menu": KEY_ESCAPE,
	"mute": KEY_M,
}
## Platzhalter in Story-Texten -> Aktion im InputMap (die übrigen benennt label() selbst).
const PLACEHOLDERS := {"use": "interact", "build": "build", "hint": "hint", "log": "logbook"}


## Legt die Aktionen an, falls es sie noch nicht gibt. Einmal beim Start aufrufen.
static func install() -> void:
	for action: String in ACTIONS:
		if InputMap.has_action(action):
			continue
		InputMap.add_action(action)
		var key := InputEventKey.new()
		key.physical_keycode = ACTIONS[action]
		InputMap.action_add_event(action, key)


## Wie die Taste für einen Platzhalter heißt, z. B. "use" -> "E".
static func label(key: String) -> String:
	if PLACEHOLDERS.has(key):
		return _key_name(PLACEHOLDERS[key])
	if ACTIONS.has(key):
		return _key_name(key)
	match key:
		"device":
			return "F1 oder ⌘T" if OS.get_name() == "macOS" else "F1 oder Strg+Umschalt+T"
		"move":
			return "WASD"
	return key


## Ersetzt alle {key:...}-Platzhalter in einem Text.
static func fill(text: String) -> String:
	var out := text
	var start := out.find("{key:")
	while start >= 0:
		var end := out.find("}", start)
		if end < 0:
			break
		var key := out.substr(start + 5, end - start - 5)
		var name := label(key)
		out = out.substr(0, start) + name + out.substr(end + 1)
		start = out.find("{key:", start + name.length())
	return out


static func _key_name(action: String) -> String:
	var code: Key = ACTIONS.get(action, KEY_NONE)
	if code == KEY_ESCAPE:
		return "Esc"
	return OS.get_keycode_string(code) if code != KEY_NONE else action
