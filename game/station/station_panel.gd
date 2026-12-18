class_name StationPanel
extends Control
## Stationsansicht mit Anzeigeleiste. Verbindet WorldLink mit der isometrischen Ansicht
## und zeigt Uhr, Energie, Sensorwarnung und die letzten Logbucheinträge.
## Mausrad oder Pinch über der Ansicht: Zoom (ganzzahlig, damit Pixel scharf bleiben).
## In der Anzeige stecken auch Aufgabe, MIRAs Stimme und was die Figur gerade tun kann;
## verdrahtet werden sie in main.gd.

const LOG_LINES := 4
const LOG_COLORS := {
	"hit": "e04848",
	"sensor_warning": "ffd36e",
	"shower": "ff6a3d",
	"morning_report": "5cdc78",
	"destroyed": "e04848",
}
const MIN_SHRINK := 1
const MAX_SHRINK := 6
## Ohne eigenes Zoomen: ein Zoomschritt je so viele Bildpunkte Fensterhöhe.
const AUTO_ZOOM_HEIGHT := 240.0
const PINCH_STEP := 0.25
## So weit (Bildschirmpixel) rückt die Station nach oben, damit unten Platz für MIRA bleibt.
const VIEW_LIFT := 60.0
## Abstand der Aktionsanzeige über dem Kopf der Figur.
const PROMPT_GAP := 6.0

## Aus, solange ein Fenster über der Station liegt (dann gehört das Mausrad dem Fenster).
var zoom_enabled := true

var _log: Array[String] = []
var _blink := 0.0
var _alert_level := 0
var _pinch := 0.0
## Vom Handgerät verdeckte Fläche (leer, wenn weggesteckt).
var _cover := Rect2()
## Hat der Spieler selbst gezoomt, bleibt sein Zoom, auch wenn sich das Fenster ändert.
var _zoomed_by_hand := false
## Ob das Gerät an der Seite steht
var _side := false

@onready var link: WorldLink = $WorldLink
@onready var container: SubViewportContainer = $ViewContainer
@onready var view: StationView = %View
@onready var space: TextureRect = %Space
@onready var planet: TextureRect = %Planet
@onready var clock_label: Label = %Clock
@onready var energy_label: Label = %Energy
@onready var link_label: Label = %Link
@onready var hint_label: Label = %Hint
@onready var alert_label: Label = %Alert
@onready var log_label: RichTextLabel = %Log
@onready var hud: MarginContainer = $Hud
@onready var objective: ObjectiveBox = %Objective
@onready var dialogue: MiraDialogue = %Dialogue
@onready var prompt: ActionPrompt = %Prompt


func _ready() -> void:
	space.texture = StationSprites.texture("space")
	planet.texture = StationSprites.texture("planet")
	link.snapshot_received.connect(_on_snapshot)
	link.log_received.connect(_on_log)
	link.connection_changed.connect(_on_connection)
	hint_label.text = "Gerät: %s" % Controls.label("device")
	_on_connection(false)
	resized.connect(_on_resized)
	_on_resized.call_deferred()


func _process(delta: float) -> void:
	_blink += delta
	if prompt.visible:
		var head := container.position + view.player_head() * container.stretch_shrink
		prompt.position = (head - Vector2(prompt.size.x / 2.0, prompt.size.y + PROMPT_GAP)).round()
	if _alert_level > 0:
		alert_label.modulate.a = (
			0.55 + 0.45 * absf(sin(_blink * (6.0 if _alert_level > 1 else 3.0)))
		)


func _input(event: InputEvent) -> void:
	if not zoom_enabled:
		return
	var pos := Vector2(-1, -1)
	var step := 0
	var button := event as InputEventMouseButton
	var pinch := event as InputEventMagnifyGesture
	if button != null and button.pressed:
		pos = button.position
		if button.button_index == MOUSE_BUTTON_WHEEL_UP:
			step = 1
		elif button.button_index == MOUSE_BUTTON_WHEEL_DOWN:
			step = -1
	elif pinch != null:
		# Trackpad: zwei Finger auseinander oder zusammen.
		pos = pinch.position
		_pinch += pinch.factor - 1.0
		if absf(_pinch) >= PINCH_STEP:
			step = 1 if _pinch > 0.0 else -1
			_pinch = 0.0
	if not container.get_global_rect().has_point(pos):
		return
	for device: Device in get_tree().get_nodes_in_group("device"):
		if device.covers(pos):
			return
	if step != 0:
		container.stretch_shrink = clampi(container.stretch_shrink + step, MIN_SHRINK, MAX_SHRINK)
		_zoomed_by_hand = true
		_apply_cover()
	if step != 0 or pinch != null:
		get_viewport().set_input_as_handled()


func _on_resized() -> void:
	if not _zoomed_by_hand:
		container.stretch_shrink = clampi(
			roundi(size.y / AUTO_ZOOM_HEIGHT), MIN_SHRINK + 1, MAX_SHRINK
		)
	_apply_cover()


## Das Handgerät meldet, welche Fläche es verdeckt. Steht es an der Seite, rückt die Station
## in den freien Teil, und die Anzeige weicht aus. Im Vollbild bleibt alles, wie es ist.
func set_cover(cover: Rect2) -> void:
	_cover = cover
	_apply_cover()


func _apply_cover() -> void:
	var free_width := _cover.position.x if _cover.has_area() else size.x
	if free_width < size.x * 0.25:
		free_width = size.x
	var hidden := size.x - free_width
	view.focus_offset = Vector2(hidden / 2.0, VIEW_LIFT) / container.stretch_shrink
	hud.add_theme_constant_override("margin_right", int(16 + hidden))
	var inner := free_width - hud.get_theme_constant("margin_left") - 16.0
	objective.fit_to(inner)
	dialogue.fit_to(inner)
	# Bei offenem Gerät ist kein Platz für die Bedienhilfe, und sie wird auch nicht gebraucht.
	# Die Verbindung zeigt dann das Gerät selbst; nur eine Störung bleibt oben stehen.
	# Was trotzdem zu breit ist, ragt nach rechts unter das Gerät (Hud wächst nur nach rechts).
	_side = hidden > 0.0
	hint_label.visible = not _side
	link_label.visible = not (_side and link.connected)


func _on_connection(connected: bool) -> void:
	link_label.visible = not (_side and connected)
	if connected:
		link_label.text = "Welt-API verbunden"
		link_label.modulate = Color("5cdc78")
	else:
		link_label.text = "keine Welt-API · docker compose up -d"
		link_label.modulate = Color("e04848")


func _on_snapshot(state: Dictionary) -> void:
	view.apply_snapshot(state)
	var sim: Dictionary = state.get("sim", {})
	var t: float = sim.get("station_time", 0.0)
	var mode := "×%d" % int(sim.get("speed", 1))
	if sim.get("sleeping", false):
		mode = "Schlafphase · noch %s" % format_duration(sim.get("sleep_until", t) - t)
	elif sim.get("paused", false):
		mode = "angehalten"
	clock_label.text = "T+ %s  %s" % [format_duration(t), mode]

	var energy: Dictionary = state.get("energy", {})
	var production := int(energy.get("production", 0))
	var demand := int(energy.get("demand", 0))
	energy_label.text = "Energie %d / %d" % [production, demand]
	energy_label.modulate = Color("e04848") if demand > production else Color("d6deea")

	if sim.get("shower_active", false):
		_set_alert("METEORITENSCHAUER", 2)
	elif sim.get("warning") is Dictionary:
		var warning: Dictionary = sim.warning
		var left: float = warning.get("start", t) - t
		_set_alert(
			(
				"Sensoren: Schauer in %s · etwa %d Einschläge"
				% [format_duration(left, true), int(warning.get("expected_hits", 0))]
			),
			1
		)
	else:
		_set_alert("", 0)


func _on_log(entry: Dictionary) -> void:
	view.on_log(entry)
	var t: float = entry.get("station_time", 0.0)
	var color: String = LOG_COLORS.get(entry.get("type", ""), "8fa0bd")
	var line := (
		"[color=#5a6488]%s[/color] [color=#%s]%s[/color]"
		% [format_duration(t), color, str(entry.get("message", "")).replace("[", "[lb]")]
	)
	_log.append(line)
	while _log.size() > LOG_LINES:
		_log.pop_front()
	log_label.text = "\n".join(_log)


func _set_alert(text: String, level: int) -> void:
	if level > _alert_level:
		Sfx.play("alarm" if level > 1 else "warning", -4.0)
	alert_label.text = text
	alert_label.visible = level > 0
	alert_label.modulate = Color("e04848") if level > 1 else Color("ffd36e")
	_alert_level = level


## Stationszeit als hh:mm (mit Sekunden als mm:ss für kurze Abstände).
@warning_ignore("integer_division")
static func format_duration(seconds: float, short := false) -> String:
	var s := maxi(int(seconds), 0)
	if short and s < 3600:
		return "%02d:%02d min" % [s / 60, s % 60]
	return "%02d:%02d" % [s / 3600, (s / 60) % 60]
