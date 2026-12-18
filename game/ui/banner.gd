class_name Banner
extends Label
## Kurze Einblendung oben: Meilensteine groß, Meldungen klein, in einem Kasten.
## Mehrere Einblendungen warten hintereinander. Sie steht rechts neben der Aufgabenbox (set_avoid)
## im freien Teil des Bildschirms (set_cover, wie bei der Stationsansicht). Reicht der Platz
## daneben nicht, rückt sie unter die Box.

enum Kind { NOTICE, MILESTONE, ACHIEVEMENT, ANTI }

const SHOW_TIME := {Kind.NOTICE: 2.5, Kind.MILESTONE: 6.0, Kind.ACHIEVEMENT: 4.0, Kind.ANTI: 4.0}
const COLORS := {
	Kind.NOTICE: Color("d6deea"),
	Kind.MILESTONE: Color("ffd36e"),
	Kind.ACHIEVEMENT: Color("5cdc78"),
	Kind.ANTI: Color("e04848"),
}
## Vielfache der Grundgröße der Pixel-Schrift (11), damit sie scharf bleibt.
const SIZES := {Kind.NOTICE: 22, Kind.MILESTONE: 33, Kind.ACHIEVEMENT: 33, Kind.ANTI: 33}
const FADE := 0.35
const TOP := 48.0  ## ohne Aufgabenbox: Abstand von oben
const GAP := 12.0

var _queue: Array = []
var _busy := false
var _cover := Rect2()
var _avoid: Control
var _box := StyleBoxFlat.new()


func _ready() -> void:
	modulate.a = 0.0
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	_box.bg_color = Color(0.043, 0.055, 0.102, 0.9)
	_box.set_border_width_all(2)
	_box.content_margin_left = 18
	_box.content_margin_right = 18
	_box.content_margin_top = 6
	_box.content_margin_bottom = 8
	add_theme_stylebox_override("normal", _box)
	get_viewport().size_changed.connect(_place)


## Vom Gerät verdeckte Fläche (leer, wenn weggesteckt).
func set_cover(cover: Rect2) -> void:
	_cover = cover
	_place()


## Die Box, die frei bleiben soll (die Aufgabe oben links).
func set_avoid(control: Control) -> void:
	_avoid = control
	control.resized.connect(_place)
	control.visibility_changed.connect(_place)


func _place() -> void:
	reset_size()
	var width := get_viewport_rect().size.x
	var free := _cover.position.x if _cover.has_area() else width
	if free < width * 0.25:
		free = width
	position = Vector2(roundf((free - size.x) / 2.0), TOP)
	if _avoid == null or not _avoid.is_visible_in_tree():
		return
	var box := _avoid.get_global_rect()
	var right := box.end.x + GAP
	if free - right >= size.x + GAP:
		position = Vector2(roundf(right + (free - right - size.x) / 2.0), box.position.y)
	else:
		position.y = roundf(box.end.y + GAP)


func show_text(text: String, kind := Kind.NOTICE) -> void:
	if kind == Kind.NOTICE and not _queue.is_empty() and _queue[-1][1] == Kind.NOTICE:
		_queue[-1] = [text, kind]  # gleichartige Meldungen nicht stapeln
	else:
		_queue.append([text, kind])
	if not _busy:
		_play_next()


func _play_next() -> void:
	if _queue.is_empty():
		_busy = false
		return
	_busy = true
	var item: Array = _queue.pop_front()
	var kind: Kind = item[1]
	text = item[0]
	add_theme_color_override("font_color", COLORS[kind])
	add_theme_font_size_override("font_size", SIZES[kind])
	_box.border_color = Color(COLORS[kind], 0.6)
	_place()
	var tween := create_tween()
	tween.tween_property(self, "modulate:a", 1.0, FADE)
	tween.tween_interval(SHOW_TIME[kind])
	tween.tween_property(self, "modulate:a", 0.0, FADE)
	tween.tween_callback(_play_next)
