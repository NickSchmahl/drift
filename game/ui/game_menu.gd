class_name GameMenu
extends Modal
## Hauptmenü beim Start und Pausenmenü (Esc). Solange es offen ist, steht die Stationszeit.
## Neues Spiel fragt vorher nach; die Welt-API setzt dann Station und Story zurück, und die
## Shell legt den alten Arbeitsordner unter ~/archiv ab.

signal new_game_requested
signal next_chapter_requested
signal quit_requested

## Sekunden zwischen zwei Bildern des Logos (Positionslichter)
const LOGO_BLINK := 0.8

var confirm: ConfirmDialog
var _started := false
var _achievements: Array = []

@onready var title_label: Label = %Title
@onready var logo: TextureRect = %Logo
@onready var subtitle: Label = %Subtitle
@onready var status: Label = %Status
@onready var main_page: Control = %MainPage
@onready var info_page: Control = %InfoPage
@onready var info_text: RichTextLabel = %InfoText
@onready var continue_button: Button = %Continue
@onready var next_button: Button = %NextChapter
@onready var new_button: Button = %NewGame
@onready var sound_button: Button = %Sound
@onready var achievements_button: Button = %AchievementsButton
@onready var controls_button: Button = %ControlsButton
@onready var quit_button: Button = %Quit
@onready var back_button: Button = %Back


func _ready() -> void:
	super._ready()
	continue_button.pressed.connect(_on_continue)
	new_button.pressed.connect(_on_new_game)
	next_button.pressed.connect(_on_next_chapter)
	controls_button.pressed.connect(func() -> void: _show_info(_controls_text()))
	achievements_button.pressed.connect(func() -> void: _show_info(_achievements_text()))
	back_button.pressed.connect(_show_main)
	quit_button.pressed.connect(quit_requested.emit)
	sound_button.pressed.connect(_toggle_sound)
	_setup_logo()


## Das Logo aus make_sprites.py; die beiden Bilder wechseln, damit die Positionslichter blinken.
func _setup_logo() -> void:
	var atlas := AtlasTexture.new()
	atlas.atlas = StationSprites.texture("logo")
	var size: Array = StationSprites.meta("logo").get("size", [1, 1])
	atlas.region = Rect2(0, 0, size[0], size[1])
	logo.texture = atlas
	var blink := Timer.new()
	blink.wait_time = LOGO_BLINK
	blink.autostart = true
	add_child(blink)
	blink.timeout.connect(
		func() -> void: atlas.region.position.x = size[0] - atlas.region.position.x
	)


func _on_open() -> void:
	title_label.text = "PAUSE"
	continue_button.text = "Spiel starten" if not _started else "Weiterspielen"
	_show_main()
	_update_sound_label()


func _toggle_sound() -> void:
	Sfx.toggle()
	_update_sound_label()


func _update_sound_label() -> void:
	sound_button.text = "Ton: an" if Sfx.enabled else "Ton: aus"


## Was unten im Menü steht: Verbindung und Stand der Geschichte.
func set_status(text: String) -> void:
	status.text = text


## Bietet das nächste Kapitel an (leer: keins).
func set_next_chapter(title: String) -> void:
	next_button.visible = not title.is_empty()
	next_button.text = "Weiter: " + title


func _on_next_chapter() -> void:
	close()
	next_chapter_requested.emit()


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


func _show_main() -> void:
	main_page.visible = true
	info_page.visible = false
	logo.visible = not _started
	title_label.visible = _started
	subtitle.visible = true
	continue_button.grab_focus()


func _show_info(text: String) -> void:
	info_text.text = text
	main_page.visible = false
	info_page.visible = true
	# Auf den Infoseiten ist der Platz für den Inhalt da.
	logo.visible = false
	title_label.visible = false
	subtitle.visible = false
	back_button.grab_focus()


## Die Erfolge aus dem Story-Stand der Welt-API.
func set_achievements(list: Array) -> void:
	_achievements = list
	var done := list.filter(func(a: Dictionary) -> bool: return a.get("unlocked", false)).size()
	achievements_button.text = "Erfolge  %d/%d" % [done, list.size()]


func _achievements_text() -> String:
	if _achievements.is_empty():
		return "Noch keine Verbindung zur Welt-API."
	var out := "[table=2]"
	for a: Dictionary in _achievements:
		var unlocked: bool = a.get("unlocked", false)
		var mark := "[color=#5cdc78]✓[/color]" if unlocked else "[color=#5a6488]·[/color]"
		var title_color := "#5a6488"
		if unlocked:
			title_color = "#e04848" if a.get("anti", false) else "#ffd36e"
		out += (
			"[cell]%s  [/cell][cell][color=%s]%s[/color]  [color=#8fa0bd]%s[/color][/cell]"
			% [mark, title_color, a.get("title", ""), StoryText.bbcode(str(a.get("text", "")))]
		)
	return out + "[/table]"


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
		["Ton an und aus", Controls.label("mute")],
		["Text im Gerät einfügen", "⌘V" if OS.get_name() == "macOS" else "Strg+Umschalt+V"],
	]
	var out := "[table=2]"
	for row: Array in rows:
		out += (
			"[cell][color=#8fa0bd]%s[/color]   [/cell][cell][color=#5fe3ff]%s[/color][/cell]" % row
		)
	out += "[/table]\n\nIm Gerät gehört Esc der Shell (für vim). Zum Wegstecken F1 oder exit."
	return out
