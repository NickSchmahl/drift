extends Control
## Setzt das Spiel zusammen: Station, Handgerät, Story, Fenster und Menü.
## Hier wird auch entschieden, wer gerade die Eingabe bekommt:
## das Gerät, ein Fenster (Modal) oder die Figur.
##
## Tasten außerhalb des Geräts (siehe Controls): {menu} Menü, {hint} Hinweis, {log} Logbuch.
## Benutzen und Bauen übernimmt Interactions.

## So lange nach dem Abschluss eines Kapitels, bis die Karte kommt (MIRA hat noch das Wort).
const CARD_DELAY := 7.0
## So lange wartet das Beenden höchstens darauf, dass die Welt-API die Pause bestätigt.
const QUIT_TIMEOUT := 1.5

var _snapshot := {}
var _story := {}
var _quitting := false

@onready var station: StationPanel = $StationPanel
@onready var device: Device = $Device
@onready var sleep_overlay: SleepOverlay = $SleepOverlay
@onready var api: WorldApi = $WorldApi
@onready var interactions: Interactions = $Interactions
@onready var banner: Banner = %Banner
@onready var menu: GameMenu = %Menu
@onready var build_menu: BuildMenu = %BuildMenu
@onready var logbook: Logbook = %Logbook
@onready var confirm: ConfirmDialog = %Confirm
@onready var chapter_card: ChapterCard = %ChapterCard
@onready var modals: Array[Modal] = [menu, build_menu, logbook, confirm, chapter_card]


func _ready() -> void:
	Controls.install()
	get_window().size_changed.connect(_fit_scale)
	_fit_scale()
	get_tree().set_auto_accept_quit(false)

	var link := station.link
	link.snapshot_received.connect(_on_snapshot)
	link.story_received.connect(_on_story)
	link.reset_received.connect(_on_reset)
	link.log_received.connect(logbook.append)
	link.connection_changed.connect(_on_connection)

	device.cover_changed.connect(station.set_cover)
	device.cover_changed.connect(banner.set_cover)
	banner.set_avoid(station.objective)
	device.toggled.connect(_on_device_toggled)

	interactions.view = station.view
	interactions.api = api
	interactions.prompt_changed.connect(station.prompt.show_prompt)
	interactions.sleep_requested.connect(_ask_sleep)
	interactions.build_requested.connect(_open_build_menu)
	interactions.notice.connect(banner.show_text)
	station.dialogue.milestone.connect(banner.show_text.bind(Banner.Kind.MILESTONE))
	station.dialogue.milestone.connect(func(_text: String) -> void: Sfx.play("milestone", -2.0))

	build_menu.api = api
	logbook.api = api
	menu.confirm = confirm
	for modal in modals:
		modal.opened.connect(_update_input)
		modal.closed.connect(_update_input)
	menu.opened.connect(_set_paused.bind(true))
	menu.closed.connect(_set_paused.bind(false))
	menu.new_game_requested.connect(_new_game)
	menu.next_chapter_requested.connect(_story_signal.bind("next_chapter"))
	chapter_card.next_chapter_requested.connect(_story_signal.bind("next_chapter"))
	menu.quit_requested.connect(_quit)
	logbook.opened.connect(_story_signal.bind("logbook_opened"))

	_on_connection(false)
	menu.open()


func _notification(what: int) -> void:
	if what == NOTIFICATION_WM_CLOSE_REQUEST:
		_quit()


func _unhandled_input(event: InputEvent) -> void:
	if event.is_echo() or device.is_open or _modal_open():
		return
	if event.is_action_pressed("menu"):
		menu.open()
	elif event.is_action_pressed("logbook"):
		logbook.open()
	elif event.is_action_pressed("hint"):
		_request_hint()
	elif event.is_action_pressed("mute"):
		Sfx.toggle()
		banner.show_text("Ton an" if Sfx.enabled else "Ton aus")
	else:
		return
	get_viewport().set_input_as_handled()


# --- Welt und Story ---------------------------------------------------------


func _on_snapshot(state: Dictionary) -> void:
	_snapshot = state
	var sim: Dictionary = state.get("sim", {})
	station.dialogue.set_game(int(sim.get("game", 0)))
	device.show_station(state)
	sleep_overlay.show_sim(sim)
	_update_input()
	_update_menu_status()


func _on_story(state: Dictionary) -> void:
	var finished: bool = (
		not _story.is_empty() and not _story.get("complete", false) and state.get("complete", false)
	)
	var begins: bool = (
		_story.get("complete", false)
		and not state.get("complete", false)
		and _story.get("chapter") != state.get("chapter")
		and int(state.get("index", 0)) == 1
	)
	if not _story.is_empty():
		_announce_achievements(_story.get("achievements", []), state.get("achievements", []))
		_announce_pages(_story.get("handbook", {}), state.get("handbook", {}))
	_story = state
	menu.set_achievements(state.get("achievements", []))
	if begins:
		banner.show_text(str(state.get("chapter", "")), Banner.Kind.MILESTONE)
		Sfx.play("chapter")
	if finished:
		get_tree().create_timer(CARD_DELAY).timeout.connect(chapter_card.show_recap.bind(state))
	station.objective.show_story(state)
	station.dialogue.show_story(state)
	_update_menu_status()


## Neu freigeschaltete Erfolge als Banner (nicht beim ersten Stand nach dem Verbinden).
func _announce_achievements(before: Array, now: Array) -> void:
	var had := {}
	for a: Dictionary in before:
		if a.get("unlocked", false):
			had[a.get("id")] = true
	for a: Dictionary in now:
		if a.get("unlocked", false) and not had.has(a.get("id")):
			var anti: bool = a.get("anti", false)
			var kind := Banner.Kind.ANTI if anti else Banner.Kind.ACHIEVEMENT
			banner.show_text("Erfolg: " + str(a.get("title", "")), kind)
			Sfx.play("explode" if anti else "milestone", -6.0)


## Neue Seiten im Feldhandbuch: eine mit Namen, mehrere als Zahl.
func _announce_pages(before: Dictionary, now: Dictionary) -> void:
	var added := int(now.get("unlocked", 0)) - int(before.get("unlocked", 0))
	if added <= 0:
		return
	var text := "Feldhandbuch: " + str(now.get("latest", ""))
	if added > 1:
		text = "Feldhandbuch: %d neue Seiten" % added
	banner.show_text(text + "  (%s)" % Controls.label("log"))


func _on_reset() -> void:
	station.dialogue.reset()
	banner.show_text("Neues Spiel", Banner.Kind.MILESTONE)


func _on_connection(connected: bool) -> void:
	if not connected:
		menu.set_status("Keine Verbindung zur Welt-API. Läuft `docker compose up -d`?")
	else:
		_update_menu_status()


func _update_menu_status() -> void:
	if not station.link.connected:
		return
	menu.set_next_chapter(str(_story.get("next", "")))
	if _story.is_empty():
		menu.set_status("Welt-API verbunden.")
	elif _story.get("complete", false):
		menu.set_status("%s · abgeschlossen. Freies Spiel." % _story.get("chapter", ""))
	else:
		menu.set_status(
			(
				"%s · Aufgabe %d von %d"
				% [
					_story.get("chapter", ""),
					int(_story.get("index", 0)),
					int(_story.get("total", 0))
				]
			)
		)


func _story_signal(name: String) -> void:
	api.post("/v1/story/signal", {"name": name})


func _request_hint() -> void:
	station.objective.hint_requested()
	api.post("/v1/story/hint", null, _on_hint)


func _on_hint(reply: WorldApi.Reply) -> void:
	if not reply.ok:
		banner.show_text("Kein Hinweis: " + reply.message)


# --- Handlungen -------------------------------------------------------------


func _open_build_menu(module: Dictionary) -> void:
	build_menu.open_for(module, _snapshot.get("energy", {}))


func _ask_sleep() -> void:
	var reconcile: Dictionary = _snapshot.get("reconcile", {})
	var text := "Acht Stunden schlafen. Solange flickt niemand von Hand."
	if reconcile.get("enabled", false):
		text += "\n[color=#5fe3ff]MIRA hält Wache und baut nach, was in deinem Code steht.[/color]"
	else:
		text += ("\n[color=#ffd36e]MIRAs Abgleich ist aus. Was nachts kaputtgeht, bleibt kaputt.[/color]")
	confirm.ask("Schlafen gehen?", text, "Gute Nacht", _sleep)


func _sleep() -> void:
	api.post("/v1/sim/sleep", {"hours": 8}, _on_sleep)


func _on_sleep(reply: WorldApi.Reply) -> void:
	if not reply.ok:
		banner.show_text("Schlafen geht gerade nicht: " + reply.message)


func _new_game() -> void:
	api.post("/v1/game/new", null, _on_new_game)


func _on_new_game(reply: WorldApi.Reply) -> void:
	if not reply.ok:
		banner.show_text("Neues Spiel fehlgeschlagen: " + reply.message)
		menu.open()


## Während das Menü offen ist, steht die Stationszeit. Beim Beenden bleibt sie stehen,
## damit draußen nichts passiert, solange niemand spielt.
func _set_paused(paused: bool) -> void:
	api.post("/v1/sim", {"paused": paused})


func _quit() -> void:
	if _quitting:
		return
	_quitting = true
	Sfx.silence()
	api.post("/v1/sim", {"paused": true}, func(_reply: WorldApi.Reply) -> void: get_tree().quit())
	get_tree().create_timer(QUIT_TIMEOUT).timeout.connect(get_tree().quit)


# --- Wer bekommt die Eingabe ---------------------------------------------------


func _on_device_toggled(open: bool) -> void:
	Sfx.play("device_open" if open else "device_close", -6.0)
	if open:
		_story_signal("device_opened")
	_update_input()


func _modal_open() -> bool:
	return modals.any(func(m: Modal) -> bool: return m.visible)


func _update_input() -> void:
	var modal := _modal_open()
	var hands_free := not (device.is_open or modal or sleep_overlay.sleeping)
	station.view.player.busy = not hands_free
	interactions.enabled = hands_free
	device.locked = modal
	station.dialogue.paused = menu.visible
	station.zoom_enabled = not modal


## Ganzzahlig skalieren, solange das Bild das Fenster fast füllt (scharfe, gleich große Pixel).
## Sonst stufenlos: Ein Fenster zwischen zwei Stufen, etwa auf einem Retina-Display, bekäme
## ganzzahlig einen breiten schwarzen Rand.
func _fit_scale() -> void:
	var win := get_window()
	var base := Vector2(win.content_scale_size)
	if base.x <= 0.0 or base.y <= 0.0:
		return
	var ratio := minf(win.size.x / base.x, win.size.y / base.y)
	var integer := ratio >= 1.0 and floorf(ratio) / ratio >= 0.9
	win.content_scale_stretch = (
		Window.CONTENT_SCALE_STRETCH_INTEGER if integer else Window.CONTENT_SCALE_STRETCH_FRACTIONAL
	)
