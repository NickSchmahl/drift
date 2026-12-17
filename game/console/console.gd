extends Control
## Bordkonsole: verbindet das GodotXterm-Terminal per TCP mit der Shell im Container (shell/).
##
## Port 7681: PTY-Sitzung. Erste Zeile ist der Handshake "DRIFT <token> <cols> <rows>".
## Port 7682: Größenänderungen als Zeilen "<token> <cols> <rows>".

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

@onready var terminal: Terminal = %Terminal
@onready var status_label: Label = %Status


func _ready() -> void:
	_token = "c%08x" % randi()
	terminal.data_sent.connect(_on_terminal_data_sent)
	terminal.grab_focus.call_deferred()
	_connect()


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
				terminal.write("\r\n\u001b[38;5;209m[Verbindung zur Shell getrennt]\u001b[0m\r\n")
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


func _on_terminal_data_sent(data: PackedByteArray) -> void:
	if _session_open and _stream.get_status() == StreamPeerTCP.STATUS_CONNECTED:
		_stream.put_data(data)


func _set_status(text: String, color: Color) -> void:
	status_label.text = text
	status_label.add_theme_color_override("font_color", color)
