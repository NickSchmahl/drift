class_name StationSprites
extends RefCounted
## Zugriff auf die erzeugten Sprites (tools/pixelart/make_sprites.py).
## sprites.json nennt pro Sprite Anker, Größe eines Bildes und Bildanzahl.
## Der Anker ist der Bildpunkt des Weltursprungs; er landet auf der Position des Nodes.

const DIR := "res://assets/sprites/"

static var _meta: Dictionary = {}


static func meta(sprite_name: String) -> Dictionary:
	if _meta.is_empty():
		var res: JSON = load(DIR + "sprites.json")
		_meta = res.data
	return _meta.get(sprite_name, {})


static func texture(sprite_name: String) -> Texture2D:
	return load(DIR + sprite_name + ".png")


## Ein Sprite2D, dessen Anker auf (0, 0) liegt.
static func make(sprite_name: String) -> Sprite2D:
	var m := meta(sprite_name)
	var s := Sprite2D.new()
	s.texture = texture(sprite_name)
	s.centered = false
	s.hframes = int(m.get("frames", 1))
	var anchor: Array = m.get("anchor", [0, 0])
	s.offset = -Vector2(anchor[0], anchor[1])
	s.set_meta("frames", s.hframes)
	return s


static func frames(sprite_name: String) -> int:
	return int(meta(sprite_name).get("frames", 1))
