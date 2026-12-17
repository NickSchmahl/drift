class_name Device
extends Control
## Das Handgerät: die Bordkonsole zum Herausholen. Liegt über der Station und gleitet
## von unten ins Bild. Umschalten mit F1, Cmd+T (macOS) oder Strg+Umschalt+T;
## bei weggelegtem Gerät auch mit Tab. Escape bleibt beim Terminal (vim).
##
## Die Konsole wird so eingebettet, dass das Terminal 1:1 in Bildschirmpixeln zeichnet
## (siehe console.gd, set_pixel_scale). Der Rahmen ist Pixel-Art aus der Pipeline.

signal toggled(open: bool)

const SLIDE_TIME := 0.22
## Anteil des Fensters, den das Gerät belegt.
const SIZE_RATIO := Vector2(0.72, 0.86)
const BOTTOM_GAP := 10.0
const DIM_ALPHA := 0.35

var is_open := false
var _tween: Tween

@onready var dim: ColorRect = $Dim
@onready var frame: NinePatchRect = $Frame
@onready var screen: Control = %Screen
@onready var console: BoardConsole = %Console


func _ready() -> void:
	add_to_group("device")
	var meta := StationSprites.meta("device_frame")
	frame.texture = StationSprites.texture("device_frame")
	var m: Array = meta.get("patch_margin", [20, 20, 20, 28])
	frame.patch_margin_left = m[0]
	frame.patch_margin_top = m[1]
	frame.patch_margin_right = m[2]
	frame.patch_margin_bottom = m[3]
	screen.offset_left = m[0]
	screen.offset_top = m[1]
	screen.offset_right = -m[2]
	screen.offset_bottom = -m[3]
	console.set_anchors_preset(Control.PRESET_TOP_LEFT)
	console.texture_filter = CanvasItem.TEXTURE_FILTER_NEAREST
	# Schrift in der Größe rastern, in der sie am Ende auf dem Bildschirm landet
	# (Skalierung 1/f mal Fensterfaktor f = 1), nicht doppelt und dann verkleinert.
	console.oversampling_with_scale = CanvasItem.OVERSAMPLING_WITH_SCALE_ENABLED

	resized.connect(_layout)
	screen.resized.connect(_fit_console)
	get_viewport().size_changed.connect(_fit_console)
	frame.hide()
	dim.color.a = 0.0
	_layout()


func _input(event: InputEvent) -> void:
	var key := event as InputEventKey
	if key == null or not key.pressed or key.echo:
		return
	var mac := OS.get_name() == "macOS"
	var toggle_key := (
		key.keycode == KEY_F1
		or (
			key.keycode == KEY_T
			and (key.meta_pressed if mac else key.ctrl_pressed and key.shift_pressed)
		)
	)
	if toggle_key or (key.keycode == KEY_TAB and not is_open):
		set_open(not is_open)
		get_viewport().set_input_as_handled()


func toggle() -> void:
	set_open(not is_open)


func set_open(value: bool) -> void:
	if value == is_open:
		return
	is_open = value
	if _tween:
		_tween.kill()
	_tween = create_tween().set_parallel().set_trans(Tween.TRANS_CUBIC)
	if value:
		frame.show()
		_tween.tween_property(frame, "position", _open_position(), SLIDE_TIME).set_ease(
			Tween.EASE_OUT
		)
		_tween.tween_property(dim, "color:a", DIM_ALPHA, SLIDE_TIME)
		console.terminal.grab_focus()
	else:
		console.terminal.release_focus()
		_tween.tween_property(frame, "position", _closed_position(), SLIDE_TIME).set_ease(
			Tween.EASE_IN
		)
		_tween.tween_property(dim, "color:a", 0.0, SLIDE_TIME)
		_tween.chain().tween_callback(frame.hide)
	toggled.emit(value)


## Ob ein Punkt (Viewport-Koordinaten) auf dem Gerät liegt.
func covers(point: Vector2) -> bool:
	return frame.visible and frame.get_global_rect().has_point(point)


func _open_position() -> Vector2:
	return Vector2((size.x - frame.size.x) / 2.0, size.y - frame.size.y - BOTTOM_GAP).round()


func _closed_position() -> Vector2:
	return Vector2((size.x - frame.size.x) / 2.0, size.y + 8.0).round()


func _layout() -> void:
	frame.size = (size * SIZE_RATIO).round()
	frame.position = _open_position() if is_open else _closed_position()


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
