extends Control
## Verbindet Station und Handgerät: Das Gerät bekommt den Stationszustand für seine
## Statusleiste, die Station erfährt, welche Fläche das Gerät verdeckt, und die Figur,
## ob sie das Gerät gerade in der Hand hat.

@onready var station: StationPanel = $StationPanel
@onready var device: Device = $Device


func _ready() -> void:
	station.link.snapshot_received.connect(device.show_station)
	device.cover_changed.connect(station.set_cover)
	device.toggled.connect(_on_device_toggled)


## Wer das Gerät in der Hand hat, läuft nicht (die Tasten gehören dann dem Terminal).
func _on_device_toggled(open: bool) -> void:
	station.view.player.busy = open
