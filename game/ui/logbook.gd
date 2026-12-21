class_name Logbook
extends Modal
## Das Logbuch der Station mit zwei Reitern (Tab wechselt):
## - Logbuch: alles, was passiert ist, mit Stationszeit. Neueste unten. Morgenberichte sind
##   hervorgehoben. Neue Einträge kommen live dazu, solange es offen ist.
## - Feldhandbuch: jede Seite von OpenTofu, die auf der Station vorkommt. Benutzte Seiten zeigen
##   Erklärung und ein Beispiel aus dem eigenen Code, die anderen nur ihre Frage.

enum Tab { LOG, HANDBOOK }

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
var _tab := Tab.LOG

@onready var text_label: RichTextLabel = %Text
@onready var status: Label = %Status
@onready var log_tab: Button = %LogTab
@onready var handbook_tab: Button = %HandbookTab


func _ready() -> void:
	super()
	log_tab.pressed.connect(show_tab.bind(Tab.LOG))
	handbook_tab.pressed.connect(show_tab.bind(Tab.HANDBOOK))


func _on_open() -> void:
	show_tab(_tab)
	text_label.grab_focus()


## Wechselt den Reiter und lädt seinen Inhalt neu.
func show_tab(tab: Tab) -> void:
	_tab = tab
	log_tab.button_pressed = tab == Tab.LOG
	handbook_tab.button_pressed = tab == Tab.HANDBOOK
	text_label.text = ""
	status.text = "Lade …"
	if tab == Tab.LOG:
		text_label.scroll_following = true
		_entries.clear()
		_load(0)
	else:
		text_label.scroll_following = false
		api.get_json("/v1/handbook", _on_handbook)


## Ein neuer Eintrag über WorldLink.
func append(entry: Dictionary) -> void:
	if not visible or _loading or _tab != Tab.LOG:
		return
	_entries.append(entry)
	text_label.append_text(_line(entry))


## Tab wechselt den Reiter. In _input, weil die Oberfläche Tab sonst für den Fokus nimmt.
func _input(event: InputEvent) -> void:
	if not visible or not event is InputEventKey:
		return
	var key := event as InputEventKey
	if key.pressed and not key.echo and key.physical_keycode == KEY_TAB:
		show_tab(Tab.HANDBOOK if _tab == Tab.LOG else Tab.LOG)
		get_viewport().set_input_as_handled()


func _load(after: int) -> void:
	_loading = true
	api.get_json("/v1/logbook?after=%d&limit=%d" % [after, PAGE], _on_page)


func _on_page(reply: WorldApi.Reply) -> void:
	if not visible or _tab != Tab.LOG:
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
		"%d Einträge  ·  Tab: Feldhandbuch  ·  Mausrad blättert  ·  %s schließt"
		% [_entries.size(), Controls.label("menu")]
	)


func _on_handbook(reply: WorldApi.Reply) -> void:
	if not visible or _tab != Tab.HANDBOOK:
		return
	if not reply.ok or not reply.data is Dictionary:
		status.text = "Feldhandbuch nicht lesbar: " + reply.message
		return
	text_label.text = handbook_text(reply.data)
	text_label.scroll_to_line(0)
	status.text = (
		"%d von %d Seiten  ·  Tab: Logbuch  ·  Mausrad blättert  ·  %s schließt"
		% [
			int(reply.data.get("unlocked", 0)),
			int(reply.data.get("total", 0)),
			Controls.label("menu")
		]
	)


## Das Feldhandbuch als BBCode: Gruppen mit ihren Seiten.
static func handbook_text(book: Dictionary) -> String:
	var out := (
		"[color=#8fa0bd]Was du von OpenTofu schon wirklich benutzt hast. "
		+ "Graue Seiten zeigen nur ihre Frage.[/color]\n"
	)
	for group: Dictionary in book.get("groups", []):
		var pages: Array = group.get("pages", [])
		out += (
			"\n[color=#5fe3ff]%s[/color]  [color=#5a6488]%d/%d[/color]\n"
			% [str(group.get("title", "")).to_upper(), int(group.get("unlocked", 0)), pages.size()]
		)
		for p: Dictionary in pages:
			out += _page_text(p)
	out += "\n[color=#5fe3ff]NICHT AUF DER STATION[/color]\n"
	for p: Dictionary in book.get("outside", []):
		out += (
			"[color=#5a6488]–  %s:[/color] [color=#5a6488]%s[/color]\n"
			% [
				str(p.get("title", "")).replace("[", "[lb]"),
				StoryText.bbcode(str(p.get("question", "")))
			]
		)
	return out


static func _page_text(p: Dictionary) -> String:
	var title := str(p.get("title", "")).replace("[", "[lb]")
	if not p.get("unlocked", false):
		return (
			"[color=#5a6488]·  %s  –  %s[/color]\n"
			% [title, str(p.get("question", "")).replace("[", "[lb]")]
		)
	var out := "[color=#5cdc78]✓[/color]  [color=#ffd36e]%s[/color]\n" % title
	out += "[indent][color=#d6deea]%s[/color]\n" % StoryText.bbcode(str(p.get("text", "")))
	var example: Dictionary = p.get("example", {}) if p.get("example") is Dictionary else {}
	var code := str(example.get("code", ""))
	if not code.is_empty():
		var where := str(example.get("file", ""))
		if not where.is_empty():
			out += "[color=#5a6488]%s:%d[/color]\n" % [where, int(example.get("line", 0))]
		for line in code.split("\n"):
			out += "[color=#5fe3ff]%s[/color]\n" % line.replace("[", "[lb]").replace("\t", "  ")
	return out + "[/indent]\n"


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
