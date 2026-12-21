# Ende-zu-Ende-Test Kapitel 3: zweiter Provider für die Fähre, Kojen aus ihrer Passagierliste,
# Schildtausch auf Mk2 ohne Lücke.
terraform {
  required_providers {
    station = {
      source  = "drift/station"
      version = "~> 0.1"
    }
  }
}

variable "api" {
  type = string
}

variable "shield_model" {
  type    = string
  default = "mk1"
}

provider "station" {}

provider "station" {
  alias    = "ferry"
  endpoint = "${var.api}/ferry"
}

data "station_manifest" "ferry" {
  provider = station.ferry
}

locals {
  shield_strength = 80
  # Beim Tausch laufen alter und neuer Schild kurz gleichzeitig.
  swap_draw = provider::station::power_for("mk1", local.shield_strength) + provider::station::power_for("mk2", local.shield_strength)
}

resource "station_module" "home" {
  name = "home"
  kind = "habitat"
}

resource "station_solar_array" "home" {
  count    = 2
  name     = "home-${count.index}"
  module   = station_module.home.id
  capacity = 70
}

resource "station_shield" "home" {
  name       = "home"
  module     = station_module.home.id
  strength   = local.shield_strength
  model      = var.shield_model
  depends_on = [station_solar_array.home]

  lifecycle {
    create_before_destroy = true
  }
}

resource "station_module" "dock" {
  name   = "dock"
  kind   = "dock"
  parent = station_module.home.id
  port   = "south"
}

resource "station_airlock" "dock" {
  module = station_module.dock.id
}

resource "station_berth" "crew" {
  for_each   = toset(data.station_manifest.ferry.passengers)
  name       = each.key
  module     = station_module.home.id
  occupant   = each.key
  depends_on = [station_solar_array.home]
}

output "passengers" {
  value = data.station_manifest.ferry.passengers
}

output "swap_draw" {
  value = local.swap_draw
}

output "shield" {
  value = { id = station_shield.home.id, model = station_shield.home.model, status = station_shield.home.status }
}
