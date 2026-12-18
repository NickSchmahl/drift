class_name Player
extends Node2D
## Die Spielfigur: ein Crewmitglied, das durch Module und Gänge läuft.
## Bewegung mit WASD oder Pfeiltasten, bildschirmbezogen (oben ist oben).
## Hat sie das Handgerät gezückt (busy), bleibt sie stehen und hält es in der Hand.
##
## Position in Weltkoordinaten (x, y auf dem Boden). Ob ein Schritt geht, entscheidet
## die Stationsansicht (StationView.can_walk); an Wänden rutscht die Figur entlang.

const SPEED := 22.0
const STEP_FPS := 8.0
## Bilder in crew.png (tools/pixelart/make_sprites.py, CREW_FRAMES)
const FRONT := 0
const BACK := 3
const DEVICE := 6
const WALK := [1, 0, 2, 0]

var world := Vector2.ZERO
var busy := false
var view: StationView

var _facing_front := true
var _flip := false
var _step := 0.0

@onready var sprite: Sprite2D = StationSprites.make("crew")


func _ready() -> void:
	add_child(sprite)


func _process(delta: float) -> void:
	var screen_dir := Vector2.ZERO
	if not busy:
		screen_dir = _input_direction()
	if screen_dir == Vector2.ZERO:
		_step = 0.0
		sprite.frame = DEVICE if busy else (FRONT if _facing_front else BACK)
		sprite.flip_h = _flip and not busy
		return
	# Bildschirmrichtung -> Weltrichtung (Umkehrung von iso bei z = 0)
	var dir := Vector2(screen_dir.x / 2.0 + screen_dir.y, screen_dir.y - screen_dir.x / 2.0)
	var move := dir.normalized() * SPEED * delta
	if view == null or view.can_walk(world + move):
		world += move
	elif view.can_walk(world + Vector2(move.x, 0)):
		world.x += move.x
	elif view.can_walk(world + Vector2(0, move.y)):
		world.y += move.y

	if screen_dir.y != 0.0:
		_facing_front = screen_dir.y > 0.0
	if screen_dir.x != 0.0:
		_flip = screen_dir.x > 0.0
	var was := int(_step)
	_step += delta * STEP_FPS
	if int(_step) != was and int(_step) % 2 == 1:
		Sfx.play("step", -10.0, 0.15)
	var base := 0 if _facing_front else BACK
	sprite.frame = base + WALK[int(_step) % WALK.size()]
	sprite.flip_h = _flip


func _input_direction() -> Vector2:
	var d := Vector2.ZERO
	if Input.is_physical_key_pressed(KEY_W) or Input.is_physical_key_pressed(KEY_UP):
		d.y -= 1.0
	if Input.is_physical_key_pressed(KEY_S) or Input.is_physical_key_pressed(KEY_DOWN):
		d.y += 1.0
	if Input.is_physical_key_pressed(KEY_A) or Input.is_physical_key_pressed(KEY_LEFT):
		d.x -= 1.0
	if Input.is_physical_key_pressed(KEY_D) or Input.is_physical_key_pressed(KEY_RIGHT):
		d.x += 1.0
	return d
