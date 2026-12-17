"""Erzeugt eine Godot-Ressourcen-UID (uid://...), wie Godot 4.4+ sie fuer .uid-Dateien und Szenen nutzt.

Gleicher Algorithmus wie ResourceUID::create_id/id_to_text in Godot 4.8.
Aufruf: python3 tools/dev/godot_uid.py [Anzahl]
"""
import secrets
import sys

CHARS = "abcdefghijklmnopqrstuvwxy012345678"


def new_uid():
    n = secrets.randbits(64) & 0x7FFFFFFFFFFFFFFF
    out = ""
    while True:
        out = CHARS[n % len(CHARS)] + out
        n //= len(CHARS)
        if not n:
            return "uid://" + out


if __name__ == "__main__":
    for _ in range(int(sys.argv[1]) if len(sys.argv) > 1 else 1):
        print(new_uid())
