class_name Device
extends Control
## Das Handgerät: die Bordkonsole zum Herausholen. Liegt über der Station.
##
## Tasten (Escape bleibt beim Terminal, wegen vim):
## - F1, Cmd+T (macOS) oder Strg+Umschalt+T: holen und wegstecken. Weggesteckt auch Tab.
## - F2 oder Cmd+Umschalt+T (macOS): zwischen Seite und Vollbild wechseln.
## - `exit` in der Shell steckt das Gerät ebenfalls weg.
##
## Seite: Das Gerät steht rechts, die Station bleibt links sichtbar (die Kamera rückt sie dorthin).
## Vollbild: Das Gerät nimmt fast alles ein; was draußen los ist, zeigt die Statusleiste im Rahmen.
##
## Die Konsole wird so eingebettet, dass das Terminal 1:1 in Bildschirmpixeln zeichnet
## (siehe console.gd, set_pixel_scale). Der Rahmen ist Pixel-Art aus der Pipeline.

signal toggled(open: bool)
## Fläche, die das geöffnete Gerät verdeckt (leer, wenn weggesteckt).
signal cover_changed(cover: Rect2)

enum Mode { SIDE, FULL }

const SLIDE_TIME := 0.22
const GAP := 10.0
const SIDE_WIDTH := 0.62
const FULL_SIZE := Vector2(0.94, 0.93)
const DIM_ALPHA := 0.55
## Lage der Leuchte im Rahmen (Kunstpixel von rechts oben, siehe make_sprites.device_frame).
const LED_FROM_RIGHT := 6
const LED_Y := 4

var is_open := false
## Gesperrt (etwa während ein Menü offen ist), lässt sich das Gerät nicht herausholen.
var locked := false
var mode := Mode.SIDE
var _tween: Tween
var _scale := 2
var _alert_level := 0
var _time := 0.0

@onready var dim: ColorRect = $Dim
@onready var frame: NinePatchRect = $Frame
@onready var screen: Control = %Screen
@onready var console: BoardConsole = %Console
@onready var status_strip: Label = %StatusStrip
@onready var led: ColorRect = %Led


func _ready() -> void:
	add_to_group("device")
	var meta := StationSprites.meta("device_frame")
	frame.texture = StationSprites.texture("device_frame")
	var m: Array = meta.get("patch_margin", [20, 20, 20, 28])
	_scale = int(meta.get("scale", 2))
	frame.patch_margin_left = m[0]
	frame.patch_margin_top = m[1]
	frame.patch_margin_right = m[2]
	frame.patch_margin_bottom = m[3]
	screen.offset_left = m[0]
	screen.offset_top = m[1]
	screen.offset_right = -m[2]
	screen.offset_bottom = -m[3]
	status_strip.offset_left = m[0]
	status_strip.offset_right = -m[2] - 6 * _scale
	status_strip.offset_top = -m[3]
	led.offset_left = -LED_FROM_RIGHT * _scale
	led.offset_right = led.offset_left + _scale
	led.offset_top = LED_Y * _scale
	led.offset_bottom = led.offset_top + _scale

	console.set_anchors_preset(Control.PRESET_TOP_LEFT)
	console.texture_filter = CanvasItem.TEXTURE_FILTER_NEAREST
	# Schrift in der Größe rastern, in der sie am Ende auf dem Bildschirm landet
	# (Skalierung 1/f mal Fensterfaktor f = 1), nicht doppelt und dann verkleinert.
	console.oversampling_with_scale = CanvasItem.OVERSAMPLING_WITH_SCALE_ENABLED

	# `exit` in der Shell steckt das Gerät weg; die Konsole verbindet im Hintergrund neu.
	console.session_ended.connect(set_open.bind(false))
	resized.connect(_layout)
	screen.resized.connect(_fit_console)
	get_viewport().size_changed.connect(_fit_console)
	frame.hide()
	dim.color.a = 0.0
	_layout()


func _process(delta: float) -> void:
	_time += delta
	var speed := 4.0 if _alert_level > 1 else 2.0
	led.visible = _alert_level > 0 and fmod(_time * speed, 1.0) < 0.5


func _input(event: InputEvent) -> void:
	var key := event as InputEventKey
	if key == null or not key.pressed or key.echo or (locked and not is_open):
		return
	var mac := OS.get_name() == "macOS"
	var chord := key.keycode == KEY_T and (key.meta_pressed if mac else key.ctrl_pressed)
	if key.keycode == KEY_F2 or (mac and chord and key.shift_pressed):
		set_mode(Mode.FULL if mode == Mode.SIDE else Mode.SIDE)
		if not is_open:
			set_open(true)
	elif (
		key.keycode == KEY_F1
		or (chord and (not key.shift_pressed if mac else key.shift_pressed))
		or (key.keycode == KEY_TAB and not is_open)
	):
		set_open(not is_open)
	else:
		return
	get_viewport().set_input_as_handled()


func toggle() -> void:
	set_open(not is_open)


func set_open(value: bool) -> void:
	if value == is_open:
		return
	is_open = value
	if value:
		frame.show()
		console.terminal.grab_focus()
	else:
		console.terminal.release_focus()
	_animate()
	toggled.emit(value)


func set_mode(value: Mode) -> void:
	mode = value
	if is_open:
		_animate()


## Ob ein Punkt (Viewport-Koordinaten) auf dem Gerät liegt.
func covers(point: Vector2) -> bool:
	return frame.visible and frame.get_global_rect().has_point(point)


## Zustand der Station für die Statusleiste. Bekommt dieselben Snapshots wie die Ansicht.
func show_station(state: Dictionary) -> void:
	var sim: Dictionary = state.get("sim", {})
	var energy: Dictionary = state.get("energy", {})
	var t: float = sim.get("station_time", 0.0)
	var production := int(energy.get("production", 0))
	var demand := int(energy.get("demand", 0))
	var parts: Array[String] = [
		"T+ " + StationPanel.format_duration(t),
		"Energie %d/%d" % [production, demand],
	]
	_alert_level = 0
	if sim.get("shower_active", false):
		parts.append("METEORITENSCHAUER")
		_alert_level = 2
	elif sim.get("warning") is Dictionary:
		var warning: Dictionary = sim.warning
		var start: float = warning.get("start", t)
		parts.append("Schauer in " + StationPanel.format_duration(start - t, true))
		_alert_level = 1
	if sim.get("sleeping", false):
		parts.append("Schlafphase")
	status_strip.text = "  ·  ".join(parts)
	var color := Color("8fa0bd")
	if _alert_level == 2:
		color = Color("e04848")
	elif _alert_level == 1 or demand > production:
		color = Color("ffd36e")
	status_strip.add_theme_color_override("font_color", color)


# --- Lage ------------------------------------------------------------------


func _target_rect() -> Rect2:
	if mode == Mode.SIDE:
		var w := roundf(size.x * SIDE_WIDTH)
		return Rect2(size.x - w - GAP, GAP, w, size.y - 2.0 * GAP)
	var full := (size * FULL_SIZE).round()
	return Rect2(((size - full) / 2.0).round(), full)


func _hidden_position(target: Rect2) -> Vector2:
	return Vector2(target.position.x, size.y + 8.0)


func _animate() -> void:
	if _tween:
		_tween.kill()
	var target := _target_rect()
	_tween = create_tween().set_parallel().set_trans(Tween.TRANS_CUBIC)
	if is_open:
		if frame.position.y >= size.y:
			frame.position = _hidden_position(target)
			frame.size = target.size
		_tween.tween_property(frame, "position", target.position, SLIDE_TIME).set_ease(
			Tween.EASE_OUT
		)
		_tween.tween_property(frame, "size", target.size, SLIDE_TIME).set_ease(Tween.EASE_OUT)
		var dim_alpha := DIM_ALPHA if mode == Mode.FULL else 0.0
		_tween.tween_property(dim, "color:a", dim_alpha, SLIDE_TIME)
		cover_changed.emit(target)
	else:
		_tween.tween_property(frame, "position", _hidden_position(target), SLIDE_TIME).set_ease(
			Tween.EASE_IN
		)
		_tween.tween_property(dim, "color:a", 0.0, SLIDE_TIME)
		_tween.chain().tween_callback(frame.hide)
		cover_changed.emit(Rect2())


func _layout() -> void:
	var target := _target_rect()
	frame.size = target.size
	frame.position = target.position if is_open else _hidden_position(target)
	if is_open:
		cover_changed.emit(target)


## Die Konsole wird um den Skalierungsfaktor des Fensters verkleinert und ihre Schrift
## um denselben Faktor vergrößert. So zeichnet GodotXterm in voller Auflösung.
func _fit_console() -> void:
	var f := get_viewport().get_final_transform().get_scale().x
	if f <= 0.0:
		return
	console.scale = Vector2.ONE / f
	console.position = Vector2.ZERO
	console.size = (screen.size * f).floor()
	console.set_pixel_scale(f)
