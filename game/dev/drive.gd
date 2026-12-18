extends SceneTree
## Testtreiber: startet das Spiel, spielt einen Ablauf aus einer Textdatei ab und speichert
## Screenshots. Damit lässt sich das Spiel ohne Mensch an der Tastatur durchspielen.
## Aufruf über tools/dev/play.sh (startet Godot in einem virtuellen Bildschirm).
##
## Befehle, einer pro Zeile (# leitet einen Kommentar ein):
##   wait 1.5          Sekunden warten
##   press F1          Taste kurz drücken, auch mit Modifikatoren: press ctrl+shift+t
##   hold d 1.2        Taste gedrückt halten (Laufen mit WASD)
##   type tofu plan\n  Text tippen; \n ist Enter, \t ist Tab
##   shot name         Screenshot nach <ausgabe>/name.png
##   click 640 360     Linksklick an eine Stelle im Fenster
##   size 1280 720     Fenstergröße ändern

const KEY_TAP := 0.05

var _out_dir := ""
var _steps: PackedStringArray = []


func _initialize() -> void:
	var args := OS.get_cmdline_user_args()
	if args.size() < 2:
		printerr("drive.gd: Aufruf mit -- <ablauf.txt> <ausgabeordner>")
		quit(2)
		return
	_steps = FileAccess.get_file_as_string(args[0]).split("\n")
	_out_dir = args[1]
	DirAccess.make_dir_recursive_absolute(_out_dir)
	change_scene_to_file.call_deferred(ProjectSettings.get_setting("application/run/main_scene"))
	_run.call_deferred()


func _run() -> void:
	await create_timer(0.5).timeout
	for raw in _steps:
		var line := raw.strip_edges()
		if line.is_empty() or line.begins_with("#"):
			continue
		print("drive: ", line)
		await _step(line)
	print("drive: fertig")
	# Ton aus und kurz warten, sonst meldet Godot das noch laufende Brummen als Leck.
	var sfx := root.get_node_or_null("Sfx")
	if sfx != null:
		sfx.silence()
		await create_timer(0.3).timeout
	quit(0)


func _step(line: String) -> void:
	var cmd := line.get_slice(" ", 0)
	var rest := line.substr(cmd.length() + 1) if line.length() > cmd.length() else ""
	var parts := rest.split(" ", false)
	match cmd:
		"wait":
			await create_timer(float(rest)).timeout
		"press":
			await _press(rest, KEY_TAP)
		"hold":
			await _press(parts[0], float(parts[1]))
		"type":
			await _type(rest.c_unescape())
		"shot":
			await _shot(rest)
		"click":
			await _click(Vector2(float(parts[0]), float(parts[1])))
		"size":
			root.size = Vector2i(int(parts[0]), int(parts[1]))
			await process_frame
		_:
			printerr("drive: unbekannter Befehl: ", line)


func _press(spec: String, seconds: float) -> void:
	var ev := _key_event(spec)
	ev.pressed = true
	Input.parse_input_event(ev)
	await create_timer(seconds).timeout
	var up := ev.duplicate() as InputEventKey
	up.pressed = false
	Input.parse_input_event(up)
	await process_frame


func _type(text: String) -> void:
	for ch in text:
		var ev := InputEventKey.new()
		match ch:
			"\n":
				ev.keycode = KEY_ENTER
			"\t":
				ev.keycode = KEY_TAB
			_:
				ev.unicode = ch.unicode_at(0)
				var upper := ch.to_upper()
				if upper.length() == 1 and upper >= "A" and upper <= "Z":
					ev.keycode = OS.find_keycode_from_string(upper)
					ev.shift_pressed = ch != ch.to_lower()
		ev.physical_keycode = ev.keycode
		ev.pressed = true
		Input.parse_input_event(ev)
		var up := ev.duplicate() as InputEventKey
		up.pressed = false
		Input.parse_input_event(up)
		await process_frame


func _key_event(spec: String) -> InputEventKey:
	var ev := InputEventKey.new()
	for token in spec.split("+"):
		match token.to_lower():
			"ctrl":
				ev.ctrl_pressed = true
			"shift":
				ev.shift_pressed = true
			"alt", "option":
				ev.alt_pressed = true
			"cmd", "meta":
				ev.meta_pressed = true
			_:
				ev.keycode = OS.find_keycode_from_string(token)
				if ev.keycode == KEY_NONE:
					printerr("drive: unbekannte Taste: ", token)
	ev.physical_keycode = ev.keycode
	return ev


func _click(pos: Vector2) -> void:
	for pressed in [true, false]:
		var ev := InputEventMouseButton.new()
		ev.button_index = MOUSE_BUTTON_LEFT
		ev.position = pos
		ev.global_position = pos
		ev.pressed = pressed
		Input.parse_input_event(ev)
		await process_frame


func _shot(shot_name: String) -> void:
	await RenderingServer.frame_post_draw
	var path := _out_dir.path_join(shot_name + ".png")
	root.get_texture().get_image().save_png(path)
	print("drive: Screenshot ", path)
