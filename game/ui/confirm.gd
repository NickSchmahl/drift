class_name ConfirmDialog
extends Modal
## Ja/Nein-Frage. Ruft bei Ja den mitgegebenen Rückruf auf, bei Nein oder Esc nichts.

var _on_yes := Callable()

@onready var title_label: Label = %Title
@onready var text_label: RichTextLabel = %Text
@onready var yes_button: Button = %Yes
@onready var no_button: Button = %No


func _ready() -> void:
	super._ready()
	yes_button.pressed.connect(_answer.bind(true))
	no_button.pressed.connect(_answer.bind(false))


func ask(title: String, text: String, yes_label: String, on_yes: Callable) -> void:
	title_label.text = title
	text_label.text = text
	yes_button.text = yes_label
	_on_yes = on_yes
	open()


func _on_open() -> void:
	yes_button.grab_focus()


func _answer(yes: bool) -> void:
	var callback := _on_yes
	_on_yes = Callable()
	close()
	if yes and callback.is_valid():
		callback.call()
