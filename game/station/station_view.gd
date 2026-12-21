class_name StationView
extends Node2D
## Isometrische Ansicht der Station. Zeigt ausschließlich, was die Welt-API meldet:
## Snapshots legen fest, was steht; Logbucheinträge vom Typ "hit" lösen Effekte aus.
##
## Anordnung (Welteinheiten wie in tools/pixelart/make_sprites.py):
## - Module liegen auf einem Raster mit Abstand GRID. Ein Modul ohne parent_id ist eine Wurzel,
##   Kinder liegen am Port ihres Elternmoduls. Dazwischen liegt ein Gang.
## - Solarpanels belegen der Reihe nach die vier Ecken ihres Moduls,
##   ab dem fünften eine Etage höher.
## - Schilde liegen als Blase über ihrem Modul.
##
## Schnittansicht: Die Spielfigur (Player) läuft durch Module und Gänge. Für den Raum, in dem
## sie steht, wird statt der Außenansicht die aufgeschnittene Fassung gezeigt (*_cut-Sprites).
## Begehbar sind das Innere der Module und die Gänge; die Kamera folgt der Figur.

const GRID := 26
const PORT_DIRS := {
	"north": Vector2i(0, -1),
	"east": Vector2i(1, 0),
	"south": Vector2i(0, 1),
	"west": Vector2i(-1, 0),
}
## Plätze für Solarpanels rund um ihr Modul, in dieser Reihenfolge. Ein Platz zu nah an einem
## anderen Modul, einem Gang oder einem Panel wird übersprungen. Sind alle belegt, geht es mit
## den ersten vier eine Etage höher weiter.
const PANEL_SLOTS: Array[Vector2] = [
	Vector2(19, -19),
	Vector2(-19, 19),
	Vector2(-19, -19),
	Vector2(19, 19),
	Vector2(25, 0),
	Vector2(0, 25),
	Vector2(0, -25),
	Vector2(-25, 0),
]
## Ein Panel bleibt außerhalb der Schildblase anderer Module (Bildraum, mit diesem Rand)
## und außerhalb dieser Ellipse (Bildraum) um andere Panels.
const PANEL_CLEAR_BUBBLE := Vector2(6, 4)
const PANEL_CLEAR_PANEL := Vector2(40, 22)
const PANEL_FLOOR := 12.0
const SHIELD_CENTER_Z := 8.0
const SHIELD_RADIUS := Vector2(42, 31)
## Richtung, aus der Meteoriten kommen (passt zum Schweif im Sprite).
const METEOR_DIR := Vector2(-2, 1)
const METEOR_FLIGHT := 0.45
const LEGACY_TINT := Color(0.92, 0.87, 0.78)
const DAMAGED_TINT := Color(0.78, 0.72, 0.72)
const SMOKE_BELOW := 50
## Innenmaß eines Moduls (halbe Kantenlänge ohne Wand) und halbe Gangbreite, in Welteinheiten.
const ROOM_INNER := 6.5
const HALF_MODULE := 8.0
const CORRIDOR_HALF := 1.5
## Bis hierhin (vom Modulmittelpunkt, in x) steht man vor einer Koje. Die Kojen liegen an der
## Wand bei x = -8 und reichen bis x = -5 (tools/pixelart/make_sprites.py, bunk).
const BUNK_REACH := -3.5
## Vom Fußpunkt der Figur bis knapp über den Kopf (Weltpixel).
const HEAD_OFFSET := Vector2(0, -20)
const REPAIR_COLOR := Color("5cdc78")
const BUILD_COLOR := Color("5fe3ff")

## Verschiebt die Bildmitte, etwa wenn das Handgerät einen Teil verdeckt (Weltpixel).
var focus_offset := Vector2.ZERO

## Schlüssel (Objekt-ID oder "cor:<Kind-ID>") -> Node2D
var _nodes := {}
## Schlüssel -> begehbare Fläche (Rect2 in Weltkoordinaten x, y)
var _walkable := {}
## Schlüssel -> Raumfläche, um zu erkennen, wo die Figur steht
var _rooms := {}
## Wo die Figur zuerst auftaucht: Mitte des ältesten Moduls
var _spawn := Vector2.ZERO
var _inside := ""
## IDs, die ein Treffer zerstört hat. Sie verschwinden erst, wenn der Meteorit angekommen ist.
var _doomed := {}
var _time := 0.0
var _shower_active := false
var _ambient_in := 1.0
var _shake := 0.0

@onready var far: Node2D = $Far
@onready var structures: Node2D = $Structures
@onready var effects: Node2D = $Effects
@onready var camera: Camera2D = $Camera
@onready var player: Player = Player.new()


func _ready() -> void:
	player.view = self
	player.visible = false
	structures.add_child(player)


static func iso(w: Vector3) -> Vector2:
	return Vector2(2.0 * (w.x - w.y), (w.x + w.y) - w.z)


# --- Zustand ----------------------------------------------------------------


func apply_snapshot(state: Dictionary) -> void:
	var sim: Dictionary = state.get("sim", {})
	_shower_active = sim.get("shower_active", false)
	var placed := _layout(state.get("objects", []))
	_walkable.clear()
	_rooms.clear()
	for key: String in placed:
		var p: Dictionary = placed[key]
		if p.has("walk"):
			_walkable[key] = p.walk
			_rooms[key] = p.room
	for key: String in _nodes.keys():
		if not placed.has(key):
			_remove(key)
	for key: String in placed:
		var p: Dictionary = placed[key]
		var node: Node2D = _nodes.get(key)
		if node == null or node.get_meta("sprite") != p.sprite:
			if node != null:
				node.queue_free()
			node = _make_node(p.sprite, p.get("cut", ""))
			structures.add_child(node)
			_nodes[key] = node
		var world: Vector3 = p.world
		var bias: float = p.get("bias", 0.0)
		node.position = iso(Vector3(world.x, world.y, 0.0)) + Vector2(0.0, bias)
		var sprite: Sprite2D = node.get_meta("sprite_node")
		sprite.position = Vector2(0.0, -world.z - bias)
		node.set_meta("object", p.get("object", {}))
		var cut: Sprite2D = _opt_meta(node, "cut_node")
		if cut != null:
			cut.position = sprite.position
		_update_smoke(node)
	_place_player()


func _layout(objects: Array) -> Dictionary:
	var by_id := {}
	for o: Dictionary in objects:
		by_id[o.id] = o
	var modules := objects.filter(func(o: Dictionary) -> bool: return o.kind == "module")
	modules.sort_custom(
		func(a: Dictionary, b: Dictionary) -> bool: return a.created_at < b.created_at
	)

	var cell := {}
	var used := {}
	var pending: Array = modules.duplicate()
	while not pending.is_empty():
		var progress := false
		for o: Dictionary in pending.duplicate():
			var parent: String = o.get("parent_id", "")
			var c: Vector2i
			if parent.is_empty() or not by_id.has(parent):
				c = _free_root_cell(used)
			elif cell.has(parent):
				c = cell[parent] + PORT_DIRS.get(o.get("port", ""), Vector2i(1, 0))
			else:
				continue
			cell[o.id] = c
			used[c] = true
			pending.erase(o)
			progress = true
		if not progress:
			var o: Dictionary = pending.pop_front()
			var c := _free_root_cell(used)
			cell[o.id] = c
			used[c] = true

	var placed := {}
	if not modules.is_empty():
		_spawn = Vector2(cell[modules[0].id]) * GRID
	for o: Dictionary in modules:
		var c: Vector2i = cell[o.id]
		var center := Vector2(c) * GRID
		var kind := str(o.get("module_kind", "habitat"))
		placed[o.id] = {
			"sprite": "module_" + kind,
			"cut": "module_" + kind + "_cut",
			"world": Vector3(center.x, center.y, 0),
			"object": o,
			"walk": Rect2(center - Vector2.ONE * ROOM_INNER, Vector2.ONE * ROOM_INNER * 2.0),
			"room": Rect2(center - Vector2.ONE * HALF_MODULE, Vector2.ONE * HALF_MODULE * 2.0),
		}
		var parent: String = o.get("parent_id", "")
		if cell.has(parent):
			var pc: Vector2i = cell[parent]
			var mid := Vector2(pc + c) * GRID / 2.0
			var along_x := c.x != pc.x
			# Gang reicht ein Stück in beide Module hinein, damit man durchs Schott kommt.
			var half := Vector2(GRID / 2.0 - HALF_MODULE + 2.0, CORRIDOR_HALF)
			if not along_x:
				half = Vector2(half.y, half.x)
			var room_half := Vector2(GRID / 2.0 - HALF_MODULE, CORRIDOR_HALF + 0.5)
			if not along_x:
				room_half = Vector2(room_half.y, room_half.x)
			var axis := "x" if along_x else "y"
			placed["cor:" + str(o.id)] = {
				"sprite": "corridor_" + axis,
				"cut": "corridor_" + axis + "_cut",
				"world": Vector3(mid.x, mid.y, 0),
				"walk": Rect2(mid - half, half * 2.0),
				"room": Rect2(mid - room_half, room_half * 2.0),
			}

	var panel_spots: Array[Vector2] = []
	var stacked := {}
	var sorted := objects.duplicate()
	sorted.sort_custom(
		func(a: Dictionary, b: Dictionary) -> bool: return a.created_at < b.created_at
	)
	for o: Dictionary in sorted:
		var module_id: String = o.get("module_id", "")
		if not cell.has(module_id):
			continue
		var base := Vector2(cell[module_id]) * GRID
		if o.kind == "solar_array":
			# Nur Module meiden, die vor dem Panel da waren: So springt ein Panel nicht weg,
			# wenn später ein Modul andockt.
			var centers: Array[Vector2] = []
			for m: Dictionary in modules:
				if m.created_at <= o.created_at:
					centers.append(Vector2(cell[m.id]) * GRID)
			var spot := _panel_spot(base, centers, panel_spots)
			var z := 0.0
			if spot.x == INF:
				var i: int = stacked.get(module_id, 0)
				stacked[module_id] = i + 1
				spot = base + PANEL_SLOTS[i % 4]
				z = (1 + floori(i / 4.0)) * PANEL_FLOOR
			else:
				panel_spots.append(spot)
			placed[o.id] = {
				"sprite": "solar_array",
				"world": Vector3(spot.x, spot.y, z),
				"object": o,
			}
		elif o.kind == "shield":
			placed[o.id] = {
				"sprite": "shield",
				"world": Vector3(base.x, base.y, 0),
				"object": o,
				"bias": 1.0,
			}
	return placed


## Der erste freie Platz für ein Panel am Modul bei base, oder (INF, INF), wenn keiner frei ist.
func _panel_spot(base: Vector2, centers: Array[Vector2], taken: Array[Vector2]) -> Vector2:
	for slot in PANEL_SLOTS:
		var spot := base + slot
		var free := true
		for c in centers:
			if c == base:
				continue
			var d := (
				iso(Vector3(spot.x - c.x, spot.y - c.y, 0.0)) / (SHIELD_RADIUS + PANEL_CLEAR_BUBBLE)
			)
			if d.length_squared() < 1.0:
				free = false
		for p in taken:
			if (
				(iso(Vector3(spot.x - p.x, spot.y - p.y, 0.0)) / PANEL_CLEAR_PANEL).length_squared()
				< 1.0
			):
				free = false
		if free:
			return spot
	return Vector2(INF, INF)


func _free_root_cell(used: Dictionary) -> Vector2i:
	var i := 0
	while used.has(Vector2i(0, 2 * i)):
		i += 1
	return Vector2i(0, 2 * i)


func _make_node(sprite_name: String, cut_name := "") -> Node2D:
	var node := Node2D.new()
	var sprite := StationSprites.make(sprite_name)
	node.add_child(sprite)
	node.set_meta("sprite", sprite_name)
	node.set_meta("sprite_node", sprite)
	if not cut_name.is_empty():
		var cut := StationSprites.make(cut_name)
		cut.visible = false
		node.add_child(cut)
		node.set_meta("cut_node", cut)
	node.set_meta("phase", randf() * 10.0)
	return node


func _remove(key: String) -> void:
	var node: Node2D = _nodes[key]
	_nodes.erase(key)
	var tw := node.create_tween()
	if _doomed.has(key):
		_doomed.erase(key)
		tw.tween_interval(METEOR_FLIGHT)
		tw.tween_callback(_explode.bind(node.position + Vector2(0, -6)))
		tw.tween_property(node, "modulate:a", 0.0, 0.15)
	else:
		tw.tween_property(node, "modulate:a", 0.0, 0.4)
	tw.tween_callback(node.queue_free)


# --- Darstellung pro Bild -------------------------------------------------------


func _process(delta: float) -> void:
	_time += delta
	for node: Node2D in _nodes.values():
		_animate(node)
	_update_player()
	_follow_camera(delta)
	if _shower_active:
		_ambient_in -= delta
		if _ambient_in <= 0.0:
			_ambient_in = randf_range(0.5, 1.6)
			_ambient_meteor()
	if _shake > 0.0:
		_shake = maxf(_shake - delta * 8.0, 0.0)
		camera.offset = Vector2(randf_range(-1, 1), randf_range(-1, 1)) * _shake
	else:
		camera.offset = Vector2.ZERO


func _animate(node: Node2D) -> void:
	var sprite: Sprite2D = node.get_meta("sprite_node")
	var phase: float = node.get_meta("phase")
	var o: Dictionary = node.get_meta("object", {})
	var frames := sprite.hframes
	if frames == 4:
		sprite.frame = int(_time * 6.0 + phase) % frames
	elif frames > 1:
		sprite.frame = int(_time / 0.7 + phase) % frames
	var cut: Sprite2D = _opt_meta(node, "cut_node")
	if cut != null and cut.hframes > 1:
		cut.frame = int(_time / 0.7 + phase) % cut.hframes

	var color := Color.WHITE
	if o.is_empty():
		node.modulate = color
		return
	var origin: String = o.get("origin", "declared")
	var status: String = o.get("status", "online")
	var health := int(o.get("health", 100))
	if origin == "legacy":
		color *= LEGACY_TINT
	if health < SMOKE_BELOW:
		color = color.lerp(color * DAMAGED_TINT, 1.0 - health / float(SMOKE_BELOW))
	if status == "unpowered":
		color.a = 0.12 + 0.08 * sin(_time * 9.0 + phase)
	elif status == "starting":
		# Ein Mk2-Schild läuft an: pulsiert langsam, hält noch nichts.
		color.a = 0.4 + 0.25 * sin(_time * 3.0 + phase)
	if origin == "provisional":
		# Provisorien flackern: unruhig, manchmal fast weg.
		var f := 0.65 + 0.25 * sin(_time * 21.0 + phase) * sin(_time * 5.3 + phase * 2.0)
		if fmod(_time + phase, 2.3) < 0.08:
			f = 0.25
		color.a *= f
	node.modulate = color


func _update_smoke(node: Node2D) -> void:
	var o: Dictionary = node.get_meta("object", {})
	var damaged: bool = (
		not o.is_empty() and o.get("kind") != "shield" and int(o.get("health", 100)) < SMOKE_BELOW
	)
	var smoke: CPUParticles2D = _opt_meta(node, "smoke")
	if damaged and smoke == null:
		smoke = _make_smoke()
		node.add_child(smoke)
		node.set_meta("smoke", smoke)
	elif not damaged and smoke != null:
		smoke.queue_free()
		node.remove_meta("smoke")


func _make_smoke() -> CPUParticles2D:
	var p := CPUParticles2D.new()
	p.texture = StationSprites.texture("smoke")
	p.amount = 10
	p.lifetime = 1.8
	p.position = Vector2(0, -12)
	p.emission_shape = CPUParticles2D.EMISSION_SHAPE_RECTANGLE
	p.emission_rect_extents = Vector2(10, 3)
	p.direction = Vector2(0.3, -1)
	p.spread = 20.0
	p.gravity = Vector2(0, -6)
	p.initial_velocity_min = 4.0
	p.initial_velocity_max = 9.0
	var ramp := Gradient.new()
	ramp.set_color(0, Color(1, 1, 1, 0.8))
	ramp.set_color(1, Color(1, 1, 1, 0))
	p.color_ramp = ramp
	return p


func _follow_camera(delta: float) -> void:
	if player.visible:
		var feet := iso(Vector3(player.world.x, player.world.y, 0.0))
		var goal := feet + Vector2(0, -10) + focus_offset
		camera.position = camera.position.lerp(goal, minf(delta * 4.0, 1.0))
		return
	if _nodes.is_empty():
		return
	var lo := Vector2(INF, INF)
	var hi := Vector2(-INF, -INF)
	for node: Node2D in _nodes.values():
		lo = lo.min(node.position)
		hi = hi.max(node.position)
	var target := (lo + hi) / 2.0 + Vector2(0, -8) + focus_offset
	camera.position = camera.position.lerp(target, minf(delta * 3.0, 1.0))


# --- Spielfigur und Schnittansicht -------------------------------------------------


## Ob die Figur an dieser Stelle (Weltkoordinaten) stehen darf.
func can_walk(p: Vector2) -> bool:
	for rect: Rect2 in _walkable.values():
		if rect.has_point(p):
			return true
	return false


func _place_player() -> void:
	if _walkable.is_empty():
		player.visible = false
		return
	if not player.visible or not can_walk(player.world):
		player.world = _spawn
		player.visible = true


## Raum der Figur bestimmen, Schnittansicht umschalten, Figur richtig einsortieren.
func _update_player() -> void:
	if not player.visible:
		_set_inside("")
		return
	var room := ""
	for key: String in _rooms:
		var rect: Rect2 = _rooms[key]
		if rect.has_point(player.world):
			room = key
			if not key.begins_with("cor:"):
				break  # Module haben Vorrang vor Gängen
	_set_inside(room)
	var feet := iso(Vector3(player.world.x, player.world.y, 0.0))
	var sort_y := feet.y
	if _nodes.has(room):
		# Nach dem Boden des eigenen Raums zeichnen, aber vor allem, was weiter vorne liegt.
		var depth: float = _nodes[room].position.y
		sort_y = clampf(feet.y, depth + 0.5, depth + GRID / 2.0 - 1.0)
	player.position = Vector2(feet.x, sort_y)
	player.sprite.position = Vector2(0, feet.y - sort_y)


func _set_inside(key: String) -> void:
	if key == _inside:
		return
	for k: String in [_inside, key]:
		var node: Node2D = _nodes.get(k)
		if node == null:
			continue
		var cut: Sprite2D = _opt_meta(node, "cut_node")
		var sprite: Sprite2D = node.get_meta("sprite_node")
		if cut != null:
			cut.visible = k == key
			sprite.visible = k != key
	_inside = key


# --- Was die Figur gerade erreichen kann --------------------------------------------


## Das Modul, in dem die Figur steht (Objekt aus dem Snapshot), sonst ein leeres Dictionary.
func current_module() -> Dictionary:
	if _inside.is_empty() or _inside.begins_with("cor:"):
		return {}
	var node: Node2D = _nodes.get(_inside)
	if node == null:
		return {}
	var object: Variant = _opt_meta(node, "object")
	return object if object is Dictionary else {}


## Ein Modul und alles, was daran hängt (Schilde, Panels), wie im letzten Snapshot.
func objects_in(module_id: String) -> Array[Dictionary]:
	var out: Array[Dictionary] = []
	for node: Node2D in _nodes.values():
		var object: Variant = _opt_meta(node, "object")
		if object is Dictionary and not object.is_empty():
			if object.get("id") == module_id or object.get("module_id") == module_id:
				out.append(object)
	return out


## Wo der Kopf der Figur im Bild der Ansicht liegt (Pixel im SubViewport).
func player_head() -> Vector2:
	return get_viewport().get_canvas_transform() * (player.global_position + HEAD_OFFSET)


## Ob die Figur in einem Habitat direkt vor den Kojen steht.
func at_bunk() -> bool:
	var module := current_module()
	if module.get("module_kind") != "habitat" or not _rooms.has(_inside):
		return false
	var room: Rect2 = _rooms[_inside]
	return player.world.x - room.get_center().x < BUNK_REACH


# --- Treffer ----------------------------------------------------------------


func on_log(entry: Dictionary) -> void:
	match entry.get("type"):
		"hit":
			_on_hit(entry.get("data", {}))
		"repaired":
			_on_repaired(entry.get("data", {}))
		"created", "adopted":
			_on_built(entry.get("data", {}))


## Von Hand geflickt: grüne Funken am Teil, damit man sieht, dass das Halten etwas bewirkt.
func _on_repaired(data: Dictionary) -> void:
	var node: Node2D = _nodes.get(str(data.get("id", "")))
	if node != null:
		_sparks(node.position + Vector2(0, -8), 16, "spark", REPAIR_COLOR)
	Sfx.play("repair", -4.0, 0.08)


## Gebaut oder in Code übernommen: Klang und ein Schauer aus hellen Funken, sobald das Teil steht.
func _on_built(data: Dictionary) -> void:
	Sfx.play("build", -6.0, 0.05)
	var id := str(data.get("id", ""))
	get_tree().create_timer(0.15).timeout.connect(
		func() -> void:
			var node: Node2D = _nodes.get(id)
			if node != null:
				_sparks(node.position + Vector2(0, -10), 20, "spark", BUILD_COLOR)
	)


func _on_hit(data: Dictionary) -> void:
	var target: String = data.get("target", "")
	var struck: String = data.get("struck", "")
	var destroyed: bool = data.get("destroyed", false)
	if destroyed:
		_doomed[struck] = true
	if not _nodes.has(target):
		_ambient_meteor(1.0)
		return
	var impact: Vector2
	var on_shield := struck != target and _nodes.has(struck)
	if on_shield:
		var center: Vector2 = _nodes[struck].position + Vector2(0, -SHIELD_CENTER_Z - 1.0)
		var a := deg_to_rad(randf_range(-80.0, -10.0))
		impact = center + Vector2(SHIELD_RADIUS.x * cos(a), SHIELD_RADIUS.y * sin(a))
	else:
		var node: Node2D = _nodes[target]
		impact = node.position + Vector2(randf_range(-10, 10), randf_range(-14, -4))
	_launch(impact, _land.bind(impact, on_shield))


func _launch(to: Vector2, on_land: Callable) -> void:
	var meteor := Node2D.new()
	meteor.add_child(StationSprites.make("meteor_trail"))
	meteor.add_child(StationSprites.make("meteor"))
	meteor.position = to - METEOR_DIR * 50.0
	effects.add_child(meteor)
	var tw := meteor.create_tween()
	tw.tween_property(meteor, "position", to, METEOR_FLIGHT)
	tw.tween_callback(on_land)
	tw.tween_callback(meteor.queue_free)


func _land(at: Vector2, on_shield: bool) -> void:
	if on_shield:
		_play_sheet("shield_hit", at, 0.06)
		_sparks(at, 6, "spark")
		_shake = maxf(_shake, 0.6)
		Sfx.play("shield_hit", -3.0, 0.1)
	else:
		_play_sheet("burst", at, 0.07)
		_sparks(at, 14, "spark")
		_sparks(at, 6, "ember")
		_shake = maxf(_shake, 1.5)
		Sfx.play("impact", 0.0, 0.1)


func _explode(at: Vector2) -> void:
	var s := _play_sheet("burst", at, 0.09)
	s.scale = Vector2(2, 2)
	_sparks(at, 30, "ember")
	_sparks(at, 20, "spark")
	_shake = 3.0
	Sfx.play("explode")


## Treffer ins Leere und Hintergrundmeteoriten während eines Schauers: fliegen nur vorbei.
func _ambient_meteor(brightness := 0.45) -> void:
	var view := get_viewport_rect().size
	var spread := Vector2(randf_range(-0.1, 0.6) * view.x, randf_range(-0.7, -0.2) * view.y)
	var start := camera.position + spread
	var meteor := Node2D.new()
	meteor.add_child(StationSprites.make("meteor_trail"))
	meteor.add_child(StationSprites.make("meteor"))
	meteor.position = start
	meteor.modulate = Color(1, 1, 1, brightness)
	far.add_child(meteor)
	var tw := meteor.create_tween()
	tw.tween_property(meteor, "position", start + METEOR_DIR * view.x * 0.45, 1.4)
	tw.tween_callback(meteor.queue_free)


func _play_sheet(sprite_name: String, at: Vector2, frame_time: float) -> Sprite2D:
	var s := StationSprites.make(sprite_name)
	s.position = at
	effects.add_child(s)
	var tw := s.create_tween()
	for i in range(1, s.hframes):
		tw.tween_interval(frame_time)
		tw.tween_callback(s.set_frame.bind(i))
	tw.tween_interval(frame_time)
	tw.tween_callback(s.queue_free)
	return s


func _sparks(at: Vector2, count: int, tex: String, tint := Color.WHITE) -> void:
	var p := CPUParticles2D.new()
	p.texture = StationSprites.texture(tex)
	p.color = tint
	p.one_shot = true
	p.explosiveness = 1.0
	p.amount = count
	p.lifetime = 0.8
	p.position = at
	p.direction = Vector2(0, -1)
	p.spread = 180.0
	p.gravity = Vector2(0, 40)
	p.initial_velocity_min = 25.0
	p.initial_velocity_max = 70.0
	p.damping_min = 20.0
	p.damping_max = 40.0
	effects.add_child(p)
	p.emitting = true
	p.finished.connect(p.queue_free)


## get_meta(key, null) meldet einen Fehler, wenn der Eintrag fehlt (null zählt nicht als
## Standardwert). Für optionale Einträge deshalb erst nachsehen.
static func _opt_meta(node: Node, key: StringName) -> Variant:
	return node.get_meta(key) if node.has_meta(key) else null
