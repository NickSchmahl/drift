class_name Modal
extends Control
## Ein Fenster über allem. Solange es offen ist, gehört die Eingabe ihm:
## Die Figur bleibt stehen, und {menu} (Esc) schließt es.

signal opened
signal closed

## Ob Esc das Fenster schließen darf.
@export var closable := true


func _ready() -> void:
	hide()


func open() -> void:
	show()
	_on_open()
	opened.emit()


func close() -> void:
	if not visible:
		return
	hide()
	closed.emit()


## Für Unterklassen: wird nach dem Öffnen aufgerufen (Fokus setzen, Inhalt laden).
func _on_open() -> void:
	pass


func _unhandled_input(event: InputEvent) -> void:
	if visible and closable and event.is_action_pressed("menu"):
		close()
		get_viewport().set_input_as_handled()
