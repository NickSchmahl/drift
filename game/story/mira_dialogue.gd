class_name MiraDialogue
extends HudBox
## MIRA spricht: Nachrichten der Story nacheinander, mit Schreibmaschine. Die letzten Zeilen
## bleiben blass darüber stehen. Stauen sich Nachrichten, geht es schneller weiter, damit
## MIRA nie hinter der Geschichte herredet.
## Klick auf den Kasten: Text sofort ganz zeigen, beim nächsten Klick weiter.
##
## Welche Nachrichten schon gezeigt wurden, steht in user://progress.cfg (je Spiel), damit nach
## einem Neustart des Clients nicht alles von vorn erzählt wird. Meilensteine zeigt der
## Kasten nicht selbst, er reicht sie über `milestone` weiter.

signal milestone(text: String)

const SAVE_PATH := "user://progress.cfg"
const CHARS_PER_SECOND := 70.0
## Alle so viele Zeichen ein leises Tippgeräusch
const TYPE_SOUND_EVERY := 3
## Nach dem Tippen bleibt eine Zeile so lange stehen: Grundzeit plus Lesezeit je Zeichen.
const READ_BASE := 2.0
const READ_PER_CHAR := 0.04
## Warten weitere Nachrichten, bleibt eine Zeile nur so lange stehen.
const QUICK_READ := 1.2
## So viele frühere Zeilen stehen blass über der aktuellen.
const HISTORY := 2
## Warten mehr Nachrichten als diese, wandern die ältesten ohne Tippen in die blassen Zeilen.
const MAX_PENDING := 2
## Ist nichts mehr zu sagen, blendet der Kasten nach dieser Zeit aus.
const LINGER := 14.0
## Kennt der Client ein Spiel noch nicht, zeigt er höchstens so viele alte Nachrichten.
const BACKLOG := 5

## Solange das Menü offen ist, schweigt MIRA.
var paused := false

var _queue: Array[Dictionary] = []
var _history: Array[String] = []
var _current := ""
var _game := -1
var _last_seen := 0
var _typing := false
var _wait := 0.0
var _linger := 0.0
var _fade: Tween

@onready var speaker: Label = %Speaker
@onready var history_label: RichTextLabel = %History
@onready var text_label: RichTextLabel = %Text
@onready var more: Label = %More


func _ready() -> void:
	hide()
	gui_input.connect(_on_gui_input)


func _process(delta: float) -> void:
	if paused:
		return
	if _typing:
		var before := text_label.visible_characters
		text_label.visible_characters += maxi(1, int(CHARS_PER_SECOND * delta + 0.5))
		if before / TYPE_SOUND_EVERY != text_label.visible_characters / TYPE_SOUND_EVERY:
			Sfx.play("type", -14.0, 0.12)
		if text_label.visible_characters >= text_label.get_total_character_count():
			_finish_typing()
		return
	if _wait > 0.0:
		_wait -= delta
		if _wait <= 0.0:
			_next()
		return
	if visible and _linger > 0.0:
		_linger -= delta
		if _linger <= 0.0:
			_fade_out()


## Aus dem Snapshot: Läuft ein anderes Spiel, beginnt das Gedächtnis von vorn.
func set_game(game: int) -> void:
	if game == _game:
		return
	var cfg := ConfigFile.new()
	cfg.load(SAVE_PATH)
	_game = game
	if int(cfg.get_value("story", "game", -1)) == game:
		_last_seen = int(cfg.get_value("story", "last_seen", 0))
	else:
		_last_seen = -1  # unbekannt: nur die letzten Nachrichten zeigen
	_queue.clear()


## Ein neues Spiel hat begonnen: alles vergessen, was gezeigt wurde.
func reset() -> void:
	_queue.clear()
	_last_seen = 0
	_wait = 0.0
	_typing = false
	_history.clear()
	_current = ""
	hide()


func show_story(state: Dictionary) -> void:
	var messages: Array = state.get("messages", [])
	var fresh: Array[Dictionary] = []
	for m: Dictionary in messages:
		if int(m.get("id", 0)) > _last_seen and not _queued(int(m.get("id", 0))):
			fresh.append(m)
	if _last_seen < 0:
		fresh = fresh.slice(maxi(0, fresh.size() - BACKLOG))
		_last_seen = 0
	for m in fresh:
		if m.get("kind") == "milestone":
			milestone.emit(str(m.get("text", "")))
			_mark_seen(int(m.get("id", 0)))
		else:
			_queue.append(m)
	if _queue.size() > 1:
		_wait = minf(_wait, QUICK_READ)
	if not _typing and _wait <= 0.0 and not _queue.is_empty():
		_next()


func _queued(id: int) -> bool:
	for m in _queue:
		if int(m.get("id", 0)) == id:
			return true
	return false


func _next() -> void:
	_wait = 0.0
	if _queue.is_empty():
		more.hide()
		_linger = LINGER
		return
	if not visible:
		_history.clear()
		_current = ""
	_push_history(_current)
	while _queue.size() > MAX_PENDING:
		_push_history(StoryText.bbcode(str(_queue.pop_front().get("text", ""))))
	var m: Dictionary = _queue.pop_front()
	_mark_seen(int(m.get("id", 0)))
	var hint: bool = m.get("kind") == "hint"
	if hint:
		Sfx.play("hint", -4.0)
	theme_type_variation = &"HintPanel" if hint else &"MiraPanel"
	speaker.text = str(m.get("from", "MIRA")).to_upper() + ("  ·  HINWEIS" if hint else "")
	_current = StoryText.bbcode(str(m.get("text", "")))
	history_label.text = "\n".join(_history)
	history_label.visible = not _history.is_empty()
	text_label.text = _current
	text_label.visible_characters = 0
	_typing = true
	more.hide()
	if _fade:
		_fade.kill()
	modulate.a = 1.0
	show()


func _push_history(line: String) -> void:
	if line.is_empty():
		return
	_history.append(line)
	_history = _history.slice(maxi(0, _history.size() - HISTORY))


func _finish_typing() -> void:
	_typing = false
	text_label.visible_characters = -1
	var length := text_label.get_total_character_count()
	_wait = READ_BASE + READ_PER_CHAR * length
	if _queue.size() > 1:
		_wait = QUICK_READ
	more.visible = not _queue.is_empty()
	if _queue.is_empty():
		_wait = 0.0
		_linger = LINGER


func _fade_out() -> void:
	_fade = create_tween()
	_fade.tween_property(self, "modulate:a", 0.0, 0.6)
	_fade.tween_callback(hide)


func _on_gui_input(event: InputEvent) -> void:
	var click := event as InputEventMouseButton
	if click == null or not click.pressed or click.button_index != MOUSE_BUTTON_LEFT:
		return
	if _typing:
		_finish_typing()
	else:
		_next()
	accept_event()


func _mark_seen(id: int) -> void:
	if id <= _last_seen:
		return
	_last_seen = id
	var cfg := ConfigFile.new()
	cfg.load(SAVE_PATH)
	cfg.set_value("story", "game", _game)
	cfg.set_value("story", "last_seen", _last_seen)
	cfg.save(SAVE_PATH)
