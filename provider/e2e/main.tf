# Ende-zu-Ende-Test: so wie ein Spieler die Station als Code anlegt.
terraform {
  required_providers {
    station = {
      source  = "drift/station"
      version = "~> 0.1"
    }
  }
}

provider "station" {}

variable "extra_shield" {
  type    = bool
  default = false
}

# Bestand der Vorgängercrew, per tofu import übernommen.
resource "station_module" "habitat" {
  name = "habitat"
  kind = "habitat"
}

resource "station_solar_array" "east" {
  name     = "east"
  module   = station_module.habitat.id
  capacity = 50
}

resource "station_shield" "habitat" {
  name     = "habitat"
  module   = station_module.habitat.id
  strength = 80

  # Ohne Panel kein Strom: erst das Panel, dann der Schild.
  depends_on = [station_solar_array.east]
}

# Zu viel für das Energiebudget, nur mit -var extra_shield=true.
resource "station_shield" "extra" {
  count    = var.extra_shield ? 1 : 0
  name     = "extra"
  module   = station_module.habitat.id
  strength = 40
}

output "shield" {
  value = {
    id     = station_shield.habitat.id
    health = station_shield.habitat.health
    status = station_shield.habitat.status
  }
}
