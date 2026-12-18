class_name ObjectiveBox
extends HudBox
## Die aktuelle Aufgabe aus der Story: Kapitel, Fortschritt, was zu tun ist.
## Steht die Aufgabe lange still, erinnert die Fußzeile an den Hinweis.

## Nach so vielen Sekunden ohne Fortschritt wird an den Hinweis erinnert.
const NUDGE_AFTER := 90.0
const FOOT_COLOR := Color("8fa0bd")
const NUDGE_COLOR := Color("ffd36e")

var _step := ""
var _idle := 0.0
var _complete := false

@onready var header: Label = %Header
@onready var progress: ProgressBar = %Progress
@onready var task_label: RichTextLabel = %Task
@onready var footer: Label = %Footer


func _ready() -> void:
	hide()


func _process(delta: float) -> void:
	if not visible or _complete:
		return
	_idle += delta
	if _idle < NUDGE_AFTER:
		return
	footer.text = "Nicht weiter? %s drücken, MIRA hilft." % Controls.label("hint")
	footer.add_theme_color_override("font_color", NUDGE_COLOR)
	footer.modulate.a = 0.6 + 0.4 * absf(sin(_idle * 2.5))


func show_story(state: Dictionary) -> void:
	if state.is_empty():
		hide()
		return
	show()
	_complete = state.get("complete", false)
	var index := int(state.get("index", 0))
	var total := maxi(int(state.get("total", 1)), 1)
	header.text = str(state.get("chapter", "")).to_upper()
	if not _complete:
		header.text += "  ·  %d/%d" % [index, total]
	progress.max_value = total
	progress.value = total if _complete else index - 1
	task_label.text = StoryText.bbcode(str(state.get("objective", "")))
	var step := str(state.get("step", ""))
	if step != _step:
		_step = step
		_calm()


## Der Spieler hat nach einem Hinweis gefragt: Die Erinnerung kann warten.
func hint_requested() -> void:
	_calm()


func _calm() -> void:
	_idle = 0.0
	footer.modulate.a = 1.0
	footer.add_theme_color_override("font_color", FOOT_COLOR)
	footer.text = (
		"%s Hinweis  ·  %s Logbuch  ·  %s Menü"
		% [Controls.label("hint"), Controls.label("log"), Controls.label("menu")]
	)
