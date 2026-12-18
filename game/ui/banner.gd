class_name Banner
extends Label
## Kurze Einblendung oben in der Mitte: Meilensteine groß, Meldungen klein.
## Mehrere Einblendungen warten hintereinander.

enum Kind { NOTICE, MILESTONE }

const SHOW_TIME := {Kind.NOTICE: 2.5, Kind.MILESTONE: 6.0}
const COLORS := {Kind.NOTICE: Color("d6deea"), Kind.MILESTONE: Color("ffd36e")}
## Vielfache der Grundgröße der Pixel-Schrift (11), damit sie scharf bleibt.
const SIZES := {Kind.NOTICE: 22, Kind.MILESTONE: 33}
const FADE := 0.35

var _queue: Array = []
var _busy := false


func _ready() -> void:
	modulate.a = 0.0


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
	var tween := create_tween()
	tween.tween_property(self, "modulate:a", 1.0, FADE)
	tween.tween_interval(SHOW_TIME[kind])
	tween.tween_property(self, "modulate:a", 0.0, FADE)
	tween.tween_callback(_play_next)
