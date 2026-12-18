extends Node
## Klänge des Spiels, als Autoload „Sfx“. Die WAV-Dateien erzeugt tools/sound/make_sfx.py.
##
## Sfx.play("impact") spielt einen Klang auf einer freien Stimme. Derselbe Klang kurz
## hintereinander wird gedrosselt, damit ein Schauer nicht zur Wand aus Lärm wird.
## Das Brummen der Station läuft als Schleife darunter. Ton an/aus wird gespeichert.

const DIR := "res://assets/sfx/"
const VOICES := 10
const SETTINGS := "user://settings.cfg"
const HUM_DB := -20.0
## Mindestabstand (Sekunden) zwischen zwei gleichen Klängen
const MIN_GAP := 0.05

var enabled := true

var _streams := {}
var _players: Array[AudioStreamPlayer] = []
var _last := {}
var _hum: AudioStreamPlayer


func _ready() -> void:
	process_mode = Node.PROCESS_MODE_ALWAYS
	var cfg := ConfigFile.new()
	if cfg.load(SETTINGS) == OK:
		enabled = cfg.get_value("audio", "enabled", true)
	for i in VOICES:
		var p := AudioStreamPlayer.new()
		add_child(p)
		_players.append(p)
	_hum = AudioStreamPlayer.new()
	_hum.stream = _looped(_stream("hum"))
	_hum.volume_db = HUM_DB
	add_child(_hum)
	_apply()
	get_tree().node_added.connect(_on_node_added)


## Vor dem Beenden aufrufen und ein paar Bilder warten: Angehaltene Wiedergaben gibt erst der
## Audio-Thread frei. Wer sofort beendet, bekommt von Godot Lecks gemeldet (das Brummen).
func silence() -> void:
	enabled = false
	_apply()


func _exit_tree() -> void:
	for p in _players + [_hum]:
		p.stream = null
	_streams.clear()


## Spielt einen Klang. pitch_jitter verstimmt zufällig um bis zu diesen Anteil.
func play(sound: String, volume_db := 0.0, pitch_jitter := 0.0) -> void:
	if not enabled:
		return
	var now := Time.get_ticks_msec() / 1000.0
	if now - float(_last.get(sound, -1.0)) < MIN_GAP:
		return
	var stream := _stream(sound)
	if stream == null:
		return
	_last[sound] = now
	var player := _free_player()
	player.stream = stream
	player.volume_db = volume_db
	player.pitch_scale = 1.0 + randf_range(-pitch_jitter, pitch_jitter)
	player.play()


func set_enabled(on: bool) -> void:
	enabled = on
	var cfg := ConfigFile.new()
	cfg.load(SETTINGS)
	cfg.set_value("audio", "enabled", on)
	cfg.save(SETTINGS)
	_apply()


func toggle() -> void:
	set_enabled(not enabled)


func _apply() -> void:
	if enabled and not _hum.playing:
		_hum.play()
	elif not enabled:
		_hum.stop()
		for p in _players:
			p.stop()


func _free_player() -> AudioStreamPlayer:
	var oldest: AudioStreamPlayer = _players[0]
	for p in _players:
		if not p.playing:
			return p
		if p.get_playback_position() > oldest.get_playback_position():
			oldest = p
	return oldest


func _stream(sound: String) -> AudioStream:
	if not _streams.has(sound):
		var path := DIR + sound + ".wav"
		_streams[sound] = load(path) if ResourceLoader.exists(path) else null
		if _streams[sound] == null:
			push_warning("Klang fehlt: " + path)
	return _streams[sound]


static func _looped(stream: AudioStream) -> AudioStream:
	var wav := stream as AudioStreamWAV
	if wav != null:
		wav.loop_mode = AudioStreamWAV.LOOP_FORWARD
		wav.loop_begin = 0
		wav.loop_end = int(round(wav.get_length() * wav.mix_rate))
	return stream


## Jeder Knopf im Spiel klickt.
func _on_node_added(node: Node) -> void:
	var button := node as BaseButton
	if button != null:
		button.pressed.connect(play.bind("ui_click", -4.0))
