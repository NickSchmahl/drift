class_name ChapterCard
extends Modal
## Abschlusskarte eines Kapitels: was man gelernt hat, in ein paar Zeilen aus der Story.

@onready var chapter_label: Label = %Chapter
@onready var recap_label: RichTextLabel = %Recap
@onready var ok_button: Button = %Ok


func _ready() -> void:
	super._ready()
	ok_button.pressed.connect(close)


func show_recap(state: Dictionary) -> void:
	chapter_label.text = str(state.get("chapter", ""))
	var lines: Array[String] = []
	for line: String in state.get("recap", []):
		lines.append("[color=#5fe3ff]›[/color]  " + StoryText.bbcode(line))
	recap_label.text = "\n".join(lines)
	open()


func _on_open() -> void:
	ok_button.grab_focus()
