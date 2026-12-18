class_name ChapterCard
extends Modal
## Abschlusskarte eines Kapitels: was man gelernt hat, in ein paar Zeilen aus der Story.
## Gibt es ein nächstes Kapitel, kann man es hier gleich beginnen oder erst frei weiterspielen.

signal next_chapter_requested

@onready var chapter_label: Label = %Chapter
@onready var recap_label: RichTextLabel = %Recap
@onready var next_button: Button = %Next
@onready var ok_button: Button = %Ok


func _ready() -> void:
	super._ready()
	ok_button.pressed.connect(close)
	next_button.pressed.connect(_on_next)


func show_recap(state: Dictionary) -> void:
	chapter_label.text = str(state.get("chapter", ""))
	var lines: Array[String] = []
	for line: String in state.get("recap", []):
		lines.append("[color=#5fe3ff]›[/color]  " + StoryText.bbcode(line))
	recap_label.text = "\n".join(lines)
	var next := str(state.get("next", ""))
	next_button.visible = not next.is_empty()
	next_button.text = "Weiter: " + next.get_slice(" · ", 0)
	ok_button.text = "Erst frei spielen" if next_button.visible else "Weiter im freien Spiel"
	open()


func _on_open() -> void:
	Sfx.play("chapter")
	(next_button if next_button.visible else ok_button).grab_focus()


func _on_next() -> void:
	close()
	next_chapter_requested.emit()
