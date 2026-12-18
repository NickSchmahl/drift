class_name SleepOverlay
extends Control
## Schlafphase: Der Bildschirm wird dunkel, die Uhr läuft im Zeitraffer, und unten steht,
## was MIRA gerade tut. Geht beim Aufwachen von selbst weg.

const FADE := 0.8

var sleeping := false
var _time := 0.0
var _tween: Tween

@onready var dim: ColorRect = $Dim
@onready var zzz: Label = %Zzz
@onready var clock: Label = %Clock
@onready var status: Label = %Status


func _ready() -> void:
	mouse_filter = Control.MOUSE_FILTER_IGNORE
	modulate.a = 0.0
	hide()


func _process(delta: float) -> void:
	if not visible:
		return
	_time += delta
	zzz.text = "Z" + " z".repeat(int(_time * 1.5) % 4)


func show_sim(sim: Dictionary) -> void:
	var now: bool = sim.get("sleeping", false)
	if now != sleeping:
		sleeping = now
		_fade(now)
		Sfx.play("sleep" if now else "wake")
	if not now:
		return
	var t := float(sim.get("station_time", 0.0))
	var left := float(sim.get("sleep_until", t)) - t
	clock.text = (
		"T+ %s  ·  Weckzeit in %s"
		% [StationPanel.format_duration(t), StationPanel.format_duration(left)]
	)
	if sim.get("reconcile_wait", false):
		status.text = "MIRA baut nach, was fehlt …"
		status.add_theme_color_override("font_color", Color("5fe3ff"))
	elif sim.get("shower_active", false):
		status.text = "Meteoritenschauer. MIRA hält Wache."
		status.add_theme_color_override("font_color", Color("ff6a3d"))
	else:
		status.text = "Du schläfst. MIRA hält Wache."
		status.add_theme_color_override("font_color", Color("8fa0bd"))


func _fade(on: bool) -> void:
	if _tween:
		_tween.kill()
	_tween = create_tween()
	if on:
		_time = 0.0
		show()
		_tween.tween_property(self, "modulate:a", 1.0, FADE)
	else:
		_tween.tween_property(self, "modulate:a", 0.0, FADE)
		_tween.tween_callback(hide)
