class_name Interactions
extends Node
## Was die Figur mit den Händen tun kann, je nachdem, wo sie steht:
## - vor der Koje im Habitat: {use} drücken, um schlafen zu gehen
## - in einem Modul mit Schaden: {use} gedrückt halten, um das schwächste Teil zu flicken
## - in einem Modul: {build} öffnet das Bauwerkzeug (ohne Dauereinblendung; das sagt die Story)
##
## Das Skript entscheidet nur und meldet sich; Schlafen und Bauen fragt main.gd nach,
## Flicken schickt es selbst an die Welt-API. Ob gerade etwas geht (kein Menü, Gerät weg,
## wach), setzt main.gd über `enabled`.

signal prompt_changed(text: String, progress: float)
signal sleep_requested
signal build_requested(module: Dictionary)
signal notice(text: String)

## So lange muss {use} gehalten werden, bis etwas geflickt ist (Sekunden).
const REPAIR_TIME := 1.1
## Ein eben geflicktes Teil wird so lange übersprungen, bis der neue Snapshot da ist.
const RECENT_REPAIR := 1.5
const KIND_NAMES := {"module": "Modul", "shield": "Schild", "solar_array": "Panel"}

var enabled := true
var view: StationView
var api: WorldApi

var _hold := 0.0
var _in_flight := false
var _recent := {}
var _prompt := ""
var _progress := -1.0


func _process(delta: float) -> void:
	_forget_recent()
	if not enabled or view == null or not view.player.visible:
		_hold = 0.0
		_show("", -1.0)
		return
	if view.at_bunk():
		_hold = 0.0
		_show("%s  Schlafen" % Controls.label("use"), -1.0)
		return
	var target := _repair_target(view.current_module())
	if target.is_empty():
		_hold = 0.0
		_show("", -1.0)
		return
	var what := (
		"%s „%s“ flicken (%d %%)"
		% [
			KIND_NAMES.get(target.kind, "Teil"),
			target.get("name", ""),
			int(target.get("health", 0))
		]
	)
	if Input.is_action_pressed("interact") and not _in_flight:
		_hold += delta
		if _hold >= REPAIR_TIME:
			_hold = 0.0
			_repair(target)
	else:
		_hold = 0.0
	_show("%s halten: %s" % [Controls.label("use"), what], _hold / REPAIR_TIME)


func _unhandled_input(event: InputEvent) -> void:
	if not enabled or view == null or event.is_echo():
		return
	if event.is_action_pressed("interact") and view.at_bunk():
		sleep_requested.emit()
		get_viewport().set_input_as_handled()
	elif event.is_action_pressed("build"):
		var module := view.current_module()
		if module.is_empty():
			notice.emit("Zum Bauen in ein Modul stellen.")
		else:
			build_requested.emit(module)
		get_viewport().set_input_as_handled()


## Das am stärksten beschädigte Teil im Modul, sonst ein leeres Dictionary.
func _repair_target(module: Dictionary) -> Dictionary:
	var best := {}
	if module.is_empty():
		return best
	for object in view.objects_in(str(module.get("id", ""))):
		var health := int(object.get("health", 100))
		if health >= 100 or _recent.has(object.get("id")):
			continue
		if best.is_empty() or health < int(best.get("health", 100)):
			best = object
	return best


func _repair(target: Dictionary) -> void:
	var id := str(target.get("id", ""))
	_in_flight = true
	api.post("/v1/objects/%s/repair" % id.uri_encode(), null, _on_repaired.bind(id))


func _on_repaired(reply: WorldApi.Reply, id: String) -> void:
	_in_flight = false
	if reply.ok:
		_recent[id] = Time.get_ticks_msec()
	else:
		notice.emit("Flicken fehlgeschlagen: " + reply.message)


func _forget_recent() -> void:
	var now := Time.get_ticks_msec()
	for id: String in _recent.keys():
		if now - int(_recent[id]) > RECENT_REPAIR * 1000.0:
			_recent.erase(id)


func _show(text: String, progress: float) -> void:
	if text == _prompt and is_equal_approx(progress, _progress):
		return
	_prompt = text
	_progress = progress
	prompt_changed.emit(text, progress)
