class_name Logbook
extends Modal
## Das Logbuch der Station: alles, was passiert ist, mit Stationszeit. Neueste unten.
## Morgenberichte sind hervorgehoben. Neue Einträge kommen live dazu, solange es offen ist.

const PAGE := 1000
const KEEP := 400
const COLORS := {
	"hit": "e04848",
	"destroyed": "e04848",
	"sensor_warning": "ffd36e",
	"shower": "ff6a3d",
	"morning_report": "5cdc78",
	"reconcile": "5fe3ff",
	"created": "d6deea",
	"repaired": "d6deea",
	"sleep": "8fa0bd",
}

var api: WorldApi
var _entries: Array[Dictionary] = []
var _loading := false

@onready var text_label: RichTextLabel = %Text
@onready var status: Label = %Status


func _on_open() -> void:
	_entries.clear()
	text_label.text = ""
	status.text = "Lade …"
	_load(0)
	text_label.grab_focus()


## Ein neuer Eintrag über WorldLink.
func append(entry: Dictionary) -> void:
	if not visible or _loading:
		return
	_entries.append(entry)
	text_label.append_text(_line(entry))


func _load(after: int) -> void:
	_loading = true
	api.get_json("/v1/logbook?after=%d&limit=%d" % [after, PAGE], _on_page)


func _on_page(reply: WorldApi.Reply) -> void:
	if not visible:
		_loading = false
		return
	if not reply.ok or not reply.data is Array:
		_loading = false
		status.text = "Logbuch nicht lesbar: " + reply.message
		return
	var page: Array = reply.data
	for entry: Dictionary in page:
		_entries.append(entry)
	if page.size() == PAGE:
		_load(int(page[-1].get("id", 0)))
		return
	_loading = false
	if _entries.size() > KEEP:
		_entries = _entries.slice(_entries.size() - KEEP)
	var out := ""
	for entry in _entries:
		out += _line(entry)
	text_label.text = out
	status.text = (
		"%d Einträge  ·  Mausrad blättert  ·  %s schließt"
		% [_entries.size(), Controls.label("menu")]
	)


static func _line(entry: Dictionary) -> String:
	var kind := str(entry.get("type", ""))
	var color: String = COLORS.get(kind, "8fa0bd")
	var time := StationPanel.format_duration(float(entry.get("station_time", 0.0)))
	var message := str(entry.get("message", "")).replace("[", "[lb]")
	if kind == "morning_report":
		var items := message.trim_prefix("Morgenbericht: ").trim_suffix(".").split(", ")
		return (
			"\n[color=#5a6488]%s[/color]  [color=#%s][b]MORGENBERICHT[/b]\n      · %s[/color]\n\n"
			% [time, color, "\n      · ".join(items)]
		)
	return "[color=#5a6488]%s[/color]  [color=#%s]%s[/color]\n" % [time, color, message]
