class_name BoardConsole
extends Control
## Bordkonsole: verbindet das GodotXterm-Terminal per TCP mit der Shell im Container (shell/).
##
## Port 7681: PTY-Sitzung. Erste Zeile ist der Handshake "DRIFT <token> <cols> <rows>".
## Port 7682: Größenänderungen als Zeilen "<token> <cols> <rows>".

## Die Shell-Sitzung ist zu Ende, etwa nach `exit`. Danach verbindet die Konsole neu.
signal session_ended

const FONT_SIZE := 16
## Beschriftung in der Pixel-Schrift: doppelte Grundgröße (siehe tools/pixelart/make_font.py).
const LABEL_SIZE := 22
const MARGINS := {"left": 16, "top": 12, "right": 16, "bottom": 16}

@export var host := "127.0.0.1"
@export var port := 7681
@export var resize_port := 7682
@export var reconnect_delay := 2.0

var _stream := StreamPeerTCP.new()
var _control := StreamPeerTCP.new()
var _token := ""
var _session_open := false
var _retry_in := 0.0
var _since_handshake := 0.0
var _sent_size := Vector2i.ZERO
## Ob die laufende Anwendung (bash, vim) Bracketed Paste eingeschaltet hat (ESC[?2004h).
var _bracketed_paste := false
## Aufgelaufene Wischbewegung (Trackpad), in Zeilen.
var _pan_lines := 0.0

@onready var terminal: Terminal = %Terminal
@onready var status_label: Label = %Status
@onready var title_label: Label = %Title
@onready var margin: MarginContainer = $Margin


func _ready() -> void:
	_token = "c%08x" % randi()
	terminal.data_sent.connect(_on_terminal_data_sent)
	_connect()


## Schärfe: GodotXterm zeichnet Text erst in eine eigene Fläche in der Größe des Terminals
## und dann als Bild. Bei Retina-Skalierung würde dieses Bild vergrößert und unscharf.
## Wer die Konsole einbettet, verkleinert sie deshalb um den Faktor f (scale = 1/f)
## und ruft dies hier auf: Schrift und Abstände wachsen um f, gezeichnet wird 1:1.
func set_pixel_scale(f: float) -> void:
	terminal.add_theme_font_size_override("font_size", roundi(FONT_SIZE * f))
	for label: Label in [title_label, status_label]:
		label.add_theme_font_size_override("font_size", roundi(LABEL_SIZE * f))
	for side: String in MARGINS:
		margin.add_theme_constant_override("margin_" + side, roundi(MARGINS[side] * f))


func _connect() -> void:
	_session_open = false
	_sent_size = Vector2i.ZERO
	_stream = StreamPeerTCP.new()
	_control = StreamPeerTCP.new()
	_stream.connect_to_host(host, port)
	_control.connect_to_host(host, resize_port)
	_set_status("verbinde mit %s:%d …" % [host, port], Color("ffd36e"))


func _process(delta: float) -> void:
	_stream.poll()
	_control.poll()
	match _stream.get_status():
		StreamPeerTCP.STATUS_CONNECTED:
			if not _session_open:
				_open_session()
			_since_handshake += delta
			_read_output()
			_sync_size()
		StreamPeerTCP.STATUS_CONNECTING:
			pass
		_:
			if _session_open:
				_session_open = false
				terminal.write(
					"\r\n\u001b[38;5;209m[Sitzung beendet, neue Sitzung folgt]\u001b[0m\r\n"
				)
				session_ended.emit()
			_set_status("keine Verbindung · docker compose up -d shell", Color("e04848"))
			_retry_in -= delta
			if _retry_in <= 0.0:
				_retry_in = reconnect_delay
				_connect()


func _open_session() -> void:
	_session_open = true
	_since_handshake = 0.0
	var term_size := Vector2i(terminal.get_cols(), terminal.get_rows())
	_stream.put_data(("DRIFT %s %d %d\n" % [_token, term_size.x, term_size.y]).to_utf8_buffer())
	_sent_size = term_size
	_set_status("verbunden · %d×%d" % [term_size.x, term_size.y], Color("5cdc78"))


func _read_output() -> void:
	var available := _stream.get_available_bytes()
	if available <= 0:
		return
	var result: Array = _stream.get_partial_data(available)
	if result[0] == OK:
		_track_paste_mode(result[1])
		terminal.write(result[1])


## Meldet Größenänderungen erst kurz nach dem Handshake, wenn die Shell ihr TTY registriert hat.
func _sync_size() -> void:
	if _since_handshake < 0.5 or _control.get_status() != StreamPeerTCP.STATUS_CONNECTED:
		return
	var term_size := Vector2i(terminal.get_cols(), terminal.get_rows())
	if term_size == _sent_size:
		return
	_control.put_data(("%s %d %d\n" % [_token, term_size.x, term_size.y]).to_utf8_buffer())
	_sent_size = term_size
	_set_status("verbunden · %d×%d" % [term_size.x, term_size.y], Color("5cdc78"))


## Kopieren und Einfügen. GodotXterm bringt nur Kopieren beim Markieren mit, Einfügen fehlt.
## macOS: Cmd+C / Cmd+V. Windows und Linux: Strg+Umschalt+C / Strg+Umschalt+V,
## denn Strg+C muss als Abbruch bei der Shell ankommen.
func _input(event: InputEvent) -> void:
	if event is InputEventPanGesture:
		_scroll_from_pan(event)
		return
	var key := event as InputEventKey
	if key == null or not key.pressed or not terminal.has_focus():
		return
	if _option_char(key):
		get_viewport().set_input_as_handled()
		return
	if key.echo:
		return
	var shortcut := (
		key.meta_pressed if OS.get_name() == "macOS" else (key.ctrl_pressed and key.shift_pressed)
	)
	if not shortcut:
		return
	if key.keycode == KEY_V:
		_paste(DisplayServer.clipboard_get())
		get_viewport().set_input_as_handled()
	elif key.keycode == KEY_C:
		var selection := terminal.copy_selection()
		if not selection.is_empty():
			DisplayServer.clipboard_set(selection)
		get_viewport().set_input_as_handled()


## macOS: Option erzeugt Zeichen (deutsche Tastatur: Option+8 = "{", Option+7 = "|",
## Option+L = "@"). GodotXterm behandelt Option aber als Alt/Meta und schickt ESC vor das
## Zeichen. Deshalb geht das erzeugte Zeichen hier direkt an die Shell, wie bei Terminal.app.
## (Option als Meta, etwa für Alt+B in bash, wäre später eine Einstellung fürs Gerät.)
func _option_char(key: InputEventKey) -> bool:
	if OS.get_name() != "macOS" or not key.alt_pressed or key.ctrl_pressed or key.meta_pressed:
		return false
	if key.unicode < 32 or key.unicode == 127:
		return false
	if _session_open:
		_stream.put_data(char(key.unicode).to_utf8_buffer())
	return true


## Trackpad und Magic Mouse liefern unter macOS Wischgesten statt Mausrad-Ereignissen.
## GodotXterm scrollt nur beim Mausrad; deshalb werden Gesten in Mausrad-Schritte übersetzt.
## Die Gesten kommen in Bildpunkten (macOS: scrollingDeltaY), nicht in Zeilen. Eine Zeile ist
## so hoch wie eine Terminalzelle, umgerechnet in Viewport-Einheiten.
func _scroll_from_pan(pan: InputEventPanGesture) -> void:
	if not terminal.is_visible_in_tree() or not terminal.get_global_rect().has_point(pan.position):
		return
	get_viewport().set_input_as_handled()
	var line_height := terminal.get_cell_size().y * terminal.get_global_transform().get_scale().y
	_pan_lines += pan.delta.y / maxf(line_height, 1.0)
	while absf(_pan_lines) >= 1.0:
		var up := _pan_lines < 0.0
		_pan_lines += 1.0 if up else -1.0
		var wheel := InputEventMouseButton.new()
		wheel.button_index = MOUSE_BUTTON_WHEEL_UP if up else MOUSE_BUTTON_WHEEL_DOWN
		wheel.pressed = true
		wheel.factor = 0.34  # GodotXterm scrollt 3 × factor Zeilen, also eine Zeile
		wheel.position = pan.position
		wheel.global_position = pan.position
		get_viewport().push_input.call_deferred(wheel, true)


func _paste(text: String) -> void:
	if text.is_empty() or not _session_open:
		return
	# Zeilenenden wie beim Tippen: Enter schickt CR.
	text = text.replace("\r\n", "\r").replace("\n", "\r")
	if _bracketed_paste:
		text = "\u001b[200~" + text + "\u001b[201~"
	_stream.put_data(text.to_utf8_buffer())


func _track_paste_mode(data: PackedByteArray) -> void:
	var text := data.get_string_from_ascii()
	var on := text.rfind("\u001b[?2004h")
	var off := text.rfind("\u001b[?2004l")
	if on > off:
		_bracketed_paste = true
	elif off > on:
		_bracketed_paste = false


func _on_terminal_data_sent(data: PackedByteArray) -> void:
	if _session_open and _stream.get_status() == StreamPeerTCP.STATUS_CONNECTED:
		_stream.put_data(data)


func _set_status(text: String, color: Color) -> void:
	status_label.text = text
	status_label.add_theme_color_override("font_color", color)
