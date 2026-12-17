# world-api

Welt-API in Go: der einzige Ort mit Spiellogik. HTTP für den Provider `drift/station`, WebSocket für den Godot-Client, SQLite für den Stationszustand. Löst Ereignisse aus (mit Seed), führt den Abgleich-Loop der Stations-KI und schreibt das Logbuch.

Prototyp-Umfang: `station_module`, `station_solar_array`, `station_shield` mit Energie-Prüfung.
