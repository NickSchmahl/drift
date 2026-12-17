extends Control
## Startszene: prüft, ob alles da ist, und wechselt dann zur Bordkonsole.
## Fehlt etwas, steht hier im Fenster, was zu tun ist, statt dass einfach nichts passiert.

const CONSOLE_SCENE := "res://console/console.tscn"

@onready var message: Label = %Message


func _ready() -> void:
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
