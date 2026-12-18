class_name StoryText
extends RefCounted
## Story-Texte der Welt-API für RichTextLabel aufbereiten: Tasten einsetzen,
## eckige Klammern entschärfen und `Befehle` hervorheben.

const CODE_COLOR := "ffd36e"


static func bbcode(text: String) -> String:
	var plain := Controls.fill(text).replace("[", "[lb]")
	var parts := plain.split("`")
	var out := ""
	for i in parts.size():
		if i % 2 == 1:
			out += "[color=#%s]%s[/color]" % [CODE_COLOR, parts[i]]
		else:
			out += parts[i]
	return out
