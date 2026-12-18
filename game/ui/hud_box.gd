class_name HudBox
extends PanelContainer
## Kasten in der Anzeige, höchstens max_width breit, aber schmaler, wenn der Platz fehlt
## (etwa wenn das Handgerät an der Seite steht). Den Platz gibt StationPanel über fit_to() vor;
## vom eigenen Container ließe er sich nicht ablesen, weil der Kasten ihn selbst aufspannt.
## Erwartet size_flags_horizontal = Anfang.

@export var max_width := 560.0


func fit_to(available: float) -> void:
	custom_minimum_size.x = clampf(available, 0.0, max_width)
