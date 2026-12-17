extends Control
## Verbindet Station und Handgerät: Das Gerät bekommt den Stationszustand für seine
## Statusleiste, die Station erfährt, welche Fläche das Gerät verdeckt.

@onready var station: StationPanel = $StationPanel
@onready var device: Device = $Device


func _ready() -> void:
	station.link.snapshot_received.connect(device.show_station)
	device.cover_changed.connect(station.set_cover)
