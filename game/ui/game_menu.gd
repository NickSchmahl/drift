class_name GameMenu
extends Modal
## Hauptmenü beim Start und Pausenmenü (Esc). Solange es offen ist, steht die Stationszeit.
## Neues Spiel fragt vorher nach; die Welt-API setzt dann Station und Story zurück, und die
## Shell legt den alten Arbeitsordner unter ~/archiv ab.

signal new_game_requested
signal quit_requested

var confirm: ConfirmDialog
var _started := false

@onready var title_label: Label = %Title
@onready var status: Label = %Status
@onready var main_page: Control = %MainPage
@onready var controls_page: Control = %ControlsPage
@onready var controls_text: RichTextLabel = %ControlsText
@onready var continue_button: Button = %Continue
@onready var new_button: Button = %NewGame
@onready var controls_button: Button = %ControlsButton
@onready var quit_button: Button = %Quit
@onready var back_button: Button = %Back


func _ready() -> void:
	super._ready()
	continue_button.pressed.connect(_on_continue)
	new_button.pressed.connect(_on_new_game)
	controls_button.pressed.connect(_show_page.bind(true))
	back_button.pressed.connect(_show_page.bind(false))
	quit_button.pressed.connect(quit_requested.emit)
	controls_text.text = _controls_text()


func _on_open() -> void:
	title_label.text = "DRIFT" if not _started else "PAUSE"
	continue_button.text = "Spiel starten" if not _started else "Weiterspielen"
	_show_page(false)


## Was unten im Menü steht: Verbindung und Stand der Geschichte.
func set_status(text: String) -> void:
	status.text = text


func close() -> void:
	if visible:
		_started = true
	super.close()


func _on_continue() -> void:
	close()


func _on_new_game() -> void:
	confirm.ask(
		"Neues Spiel?",
		(
			"Die Station wird zurückgesetzt, und die Geschichte beginnt von vorn.\n"
			+ "Dein Arbeitsordner wandert nach [color=#ffd36e]~/archiv[/color]; "
			+ "nichts geht verloren."
		),
		"Neu anfangen",
		_confirmed_new_game
	)


func _confirmed_new_game() -> void:
	close()
	new_game_requested.emit()


func _show_page(controls: bool) -> void:
	main_page.visible = not controls
	controls_page.visible = controls
	if controls:
		back_button.grab_focus()
	else:
		continue_button.grab_focus()


static func _controls_text() -> String:
	var rows := [
		["Gehen", Controls.label("move")],
		["Gerät holen und wegstecken", Controls.label("device")],
		["Gerät: Seite oder Vollbild", "F2" + (" oder ⌘⇧T" if OS.get_name() == "macOS" else "")],
		["Benutzen, Flicken (halten), Schlafen", Controls.label("use")],
		["Bauwerkzeug", Controls.label("build")],
		["Hinweis von MIRA", Controls.label("hint")],
		["Logbuch", Controls.label("log")],
		["Menü, Fenster schließen", Controls.label("menu")],
		["Zoom", "Mausrad oder Trackpad"],
		["Text im Gerät einfügen", "⌘V" if OS.get_name() == "macOS" else "Strg+Umschalt+V"],
	]
	var out := "[table=2]"
	for row: Array in rows:
		out += (
			"[cell][color=#8fa0bd]%s[/color]   [/cell][cell][color=#5fe3ff]%s[/color][/cell]" % row
		)
	out += "[/table]\n\nIm Gerät gehört Esc der Shell (für vim). Zum Wegstecken F1 oder exit."
	return out
