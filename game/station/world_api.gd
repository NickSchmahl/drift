class_name WorldApi
extends Node
## Anfragen an die Welt-API über HTTP (die Gegenrichtung zu WorldLink, das nur zuhört).
##
## Jede Anfrage bekommt ein eigenes HTTPRequest, das sich danach selbst entfernt.
## Der Rückruf bekommt ein Reply: ok, HTTP-Status, die gelesene JSON-Antwort und bei Fehlern
## einen Satz, den man dem Spieler zeigen kann (aus {"error": {"summary", "detail"}}).

const TIMEOUT := 8.0


class Reply:
	extends RefCounted
	var ok := false
	var status := 0
	var data: Variant = null
	var message := ""


var base_url := ""


func _ready() -> void:
	base_url = OS.get_environment("DRIFT_API")
	if base_url.is_empty():
		base_url = "http://127.0.0.1:8080"
	base_url = base_url.trim_suffix("/")


func get_json(path: String, done := Callable()) -> void:
	_send(HTTPClient.METHOD_GET, path, null, done)


func post(path: String, body: Variant = null, done := Callable()) -> void:
	_send(HTTPClient.METHOD_POST, path, body, done)


func _send(method: HTTPClient.Method, path: String, body: Variant, done: Callable) -> void:
	var http := HTTPRequest.new()
	http.timeout = TIMEOUT
	add_child(http)
	http.request_completed.connect(_on_completed.bind(http, done))
	var headers := PackedStringArray()
	var payload := ""
	if body != null:
		headers.append("Content-Type: application/json")
		payload = JSON.stringify(body)
	var err := http.request(base_url + path, headers, method, payload)
	if err != OK:
		http.queue_free()
		var reply := Reply.new()
		reply.message = "Anfrage nicht möglich (%s)" % error_string(err)
		_deliver(done, reply)


func _on_completed(
	result: int,
	status: int,
	_headers: PackedStringArray,
	raw: PackedByteArray,
	http: HTTPRequest,
	done: Callable
) -> void:
	http.queue_free()
	var reply := Reply.new()
	reply.status = status
	if result != HTTPRequest.RESULT_SUCCESS:
		reply.message = "Welt-API nicht erreichbar"
		_deliver(done, reply)
		return
	var text := raw.get_string_from_utf8()
	if not text.is_empty():
		reply.data = JSON.parse_string(text)
	reply.ok = status >= 200 and status < 300
	if not reply.ok:
		reply.message = error_message(reply.data, status)
	_deliver(done, reply)


func _deliver(done: Callable, reply: Reply) -> void:
	if done.is_valid():
		done.call(reply)


## Fehlertext aus einer Antwort der Welt-API, z. B. „Nicht genug Energie: …“.
static func error_message(data: Variant, status: int) -> String:
	if data is Dictionary and data.get("error") is Dictionary:
		var e: Dictionary = data.error
		var summary := str(e.get("summary", ""))
		var detail := str(e.get("detail", ""))
		if not detail.is_empty():
			return "%s: %s" % [summary, detail]
		if not summary.is_empty():
			return summary
	return "Fehler %d" % status
