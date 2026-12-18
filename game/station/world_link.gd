class_name WorldLink
extends Node
## Verbindung zur Welt-API über WebSocket (/v1/ws). Der Client hört nur zu.
##
## Nachrichten, je eine JSON-Textnachricht:
##   {"type": "snapshot", "state": {...}}   beim Verbinden und bei jeder Änderung
##   {"type": "log", "entry": {...}}        jeder neue Logbucheintrag, sofort
##   {"type": "story", "story": {...}}      Stand der Geschichte, beim Verbinden und bei Änderung
##   {"type": "reset"}                      ein neues Spiel hat begonnen
## Die Adresse kommt aus DRIFT_API (wie in der Shell), sonst http://127.0.0.1:8080.

signal snapshot_received(state: Dictionary)
signal log_received(entry: Dictionary)
signal story_received(state: Dictionary)
signal reset_received
signal connection_changed(connected: bool)

@export var reconnect_delay := 2.0

var url := ""
var connected := false

var _ws := WebSocketPeer.new()
var _retry_in := 0.0


func _ready() -> void:
	var api := OS.get_environment("DRIFT_API")
	if api.is_empty():
		api = "http://127.0.0.1:8080"
	url = api.replace("https://", "wss://").replace("http://", "ws://").trim_suffix("/") + "/v1/ws"
	_connect()


func _connect() -> void:
	_ws = WebSocketPeer.new()
	_ws.inbound_buffer_size = 1 << 20
	var err := _ws.connect_to_url(url)
	if err != OK:
		_retry_in = reconnect_delay


func _process(delta: float) -> void:
	_ws.poll()
	match _ws.get_ready_state():
		WebSocketPeer.STATE_OPEN:
			if not connected:
				_set_connected(true)
			while _ws.get_available_packet_count() > 0:
				_handle(_ws.get_packet().get_string_from_utf8())
		WebSocketPeer.STATE_CLOSED:
			if connected:
				_set_connected(false)
			_retry_in -= delta
			if _retry_in <= 0.0:
				_retry_in = reconnect_delay
				_connect()


func _set_connected(value: bool) -> void:
	connected = value
	connection_changed.emit(value)


func _handle(text: String) -> void:
	var msg: Variant = JSON.parse_string(text)
	if typeof(msg) != TYPE_DICTIONARY:
		return
	match msg.get("type", ""):
		"snapshot":
			snapshot_received.emit(msg.get("state", {}))
		"log":
			log_received.emit(msg.get("entry", {}))
		"story":
			story_received.emit(msg.get("story", {}))
		"reset":
			reset_received.emit()
