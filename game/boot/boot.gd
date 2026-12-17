extends Control
## Startszene: prüft, ob alles da ist, und wechselt dann zur Bordkonsole.
## Fehlt etwas, steht hier im Fenster, was zu tun ist, statt dass einfach nichts passiert.

const CONSOLE_SCENE := "res://console/console.tscn"

@onready var message: Label = %Message


func _ready() -> void:
	_fit_window()
	if not ClassDB.class_exists("Terminal"):
		_fail(
			(
				"Das Terminal-Addon GodotXterm fehlt oder ist nicht geladen.\n\n"
				+ "1. Im Repo ausführen: tools/dev/install-godot-xterm.sh\n"
				+ "2. Godot-Editor neu starten (Projekt → Projekt neu laden).\n\n"
				+ "Details stehen unten im Bereich „Ausgabe“."
			)
		)
		return
	get_tree().change_scene_to_file.call_deferred(CONSOLE_SCENE)


func _fail(text: String) -> void:
	message.text = text
	push_error(text)


## Auf HiDPI-Bildschirmen (Retina) ist ein 1280×720-Fenster in echten Pixeln nur halb so groß.
## Das Fenster wird deshalb um den Bildschirmfaktor vergrößert. „canvas_items“ skaliert den
## Inhalt mit und zeichnet Schrift in voller Auflösung.
## Im Editor eingebettet bestimmt der Editor die Größe.
func _fit_window() -> void:
	if Engine.is_embedded_in_editor():
		return
	var screen_scale := DisplayServer.screen_get_scale(DisplayServer.SCREEN_OF_MAIN_WINDOW)
	if screen_scale <= 1.0:
		return
	var window := get_window()
	var base := Vector2(
		ProjectSettings.get_setting("display/window/size/viewport_width"),
		ProjectSettings.get_setting("display/window/size/viewport_height")
	)
	var usable := Vector2(DisplayServer.screen_get_usable_rect(window.current_screen).size) * 0.9
	var factor := minf(screen_scale, minf(usable.x / base.x, usable.y / base.y))
	if factor <= 1.0:
		return
	window.size = Vector2i(base * factor)
	window.move_to_center()
