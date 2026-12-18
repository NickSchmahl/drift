class_name BuildMenu
extends Modal
## Das Bauwerkzeug: schweißt von Hand etwas an das Modul, in dem die Figur steht.
## Was so entsteht, ist „provisional“: schnell da, schwach, und es steht in keinem Code.
## Dauerhaftes baut man mit tofu.

## Was das Werkzeug kann. energy = Bedarf laut Welt-API (Schild: Stärke / 2).
const BLUEPRINTS: Array[Dictionary] = [
	{
		"title": "Notschild",
		"collection": "shields",
		"name": "notschild",
		"body": {"strength": 40},
		"energy": 20,
		"text": "Angeschweißt. Hält wenig aus und muss geflickt werden.",
	},
]

var api: WorldApi
var _module := {}
var _free_energy := 0

@onready var title_label: Label = %Title
@onready var items: VBoxContainer = %Items
@onready var status: Label = %Status


func open_for(module: Dictionary, energy: Dictionary) -> void:
	_module = module
	_free_energy = int(energy.get("production", 0)) - int(energy.get("demand", 0))
	open()


func _on_open() -> void:
	title_label.text = "BAUWERKZEUG  ·  Modul „%s“" % _module.get("name", "?")
	status.text = "Freie Energie: %d" % _free_energy
	status.remove_theme_color_override("font_color")
	for child in items.get_children():
		child.queue_free()
	var first: Button = null
	for blueprint in BLUEPRINTS:
		var button := Button.new()
		button.alignment = HORIZONTAL_ALIGNMENT_LEFT
		button.text = "%s  ·  %d Energie\n%s" % [blueprint.title, blueprint.energy, blueprint.text]
		button.pressed.connect(_build.bind(blueprint, button))
		items.add_child(button)
		if first == null:
			first = button
	if first != null:
		first.grab_focus()


func _build(blueprint: Dictionary, button: Button) -> void:
	button.disabled = true
	status.text = "Schweiße …"
	var body: Dictionary = blueprint.body.duplicate()
	body["name"] = blueprint.name
	body["module_id"] = _module.get("id", "")
	body["origin"] = "provisional"
	api.post("/v1/" + blueprint.collection, body, _on_built.bind(blueprint, button))


func _on_built(reply: WorldApi.Reply, blueprint: Dictionary, button: Button) -> void:
	if not is_instance_valid(button):
		return
	button.disabled = false
	if reply.ok:
		close()
		return
	status.text = "%s geht nicht: %s" % [blueprint.title, reply.message]
	status.add_theme_color_override("font_color", Color("e04848"))
