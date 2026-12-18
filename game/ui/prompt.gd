class_name ActionPrompt
extends PanelContainer
## Zeigt, was die Figur gerade tun kann („E  Schlafen“), und beim Halten den Fortschritt.

@onready var label: Label = %Label
@onready var bar: ProgressBar = %Bar


func _ready() -> void:
	hide()


func show_prompt(text: String, progress: float) -> void:
	visible = not text.is_empty()
	label.text = text
	bar.visible = progress >= 0.0
	bar.value = clampf(progress, 0.0, 1.0)
	reset_size()  # frei platziert: ohne Container schrumpft der Kasten sonst nicht mit
