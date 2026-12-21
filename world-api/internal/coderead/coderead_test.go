package coderead

import (
	"strings"
	"testing"
)

const mainTF = `terraform {
  required_version = ">= 1.12"
  required_providers {
    station = {
      source  = "drift/station"
      version = "~> 0.1"
    }
  }
  backend "http" {
    address = "http://world-api:8080/v1/archive/station"
  }
  encryption {
    key_provider "pbkdf2" "main" {
      passphrase = var.passphrase
    }
    method "aes_gcm" "main" {
      keys = key_provider.pbkdf2.main
    }
    state {
      method = method.aes_gcm.main
      fallback {
        method = method.aes_gcm.old
      }
    }
  }
}

provider "station" {
  alias = "ferry"
}

variable "sectors" {
  type = map(number)
  validation {
    condition     = alltrue([for s in values(var.sectors) : s <= 100])
    error_message = "Zu stark."
  }
}

variable "code" {
  type      = string
  sensitive = true
  ephemeral = true
}

locals {
  total = sum(values(var.sectors))
}

resource "station_shield" "sector" {
  for_each = var.sectors
  module   = station_module.habitat.id
  strength = each.value > 50 ? each.value : 50
  access_code_wo = var.code

  lifecycle {
    create_before_destroy = true
    ignore_changes        = [strength]
    precondition {
      condition     = local.total < 200
      error_message = "Zu viel."
    }
  }

  dynamic "segment" {
    for_each = ["north"]
    content {
      direction = segment.value
    }
  }
}

resource "terraform_data" "maintenance" {
  input = provider::station::power_for(80)
}

data "station_debris" "field" {
  provider = station.ferry
}

data "terraform_remote_state" "antenna" {
  backend = "http"
}

module "habitat" {
  source   = "./modules/habitat"
  for_each = toset(["a", "b"])
}

module "official" {
  source = "git::file:///srv/bauplaene.git//habitat?ref=v1.0"
}

module "early" {
  source = "git::file:///srv/bauplaene.git//habitat?ref=${var.version}"
}

moved {
  from = station_module.habitat
  to   = module.habitat["a"].station_module.this
}

import {
  for_each = data.station_debris.field.parts
  to       = station_solar_array.salvage[each.key]
  id       = each.value
}

removed {
  from = station_module.storage
  lifecycle {
    destroy = false
  }
}

check "shields" {
  data "station_forecast" "next" {}
  assert {
    condition     = station_shield.sector["a"].strength > 10
    error_message = "Schwach."
  }
}

output "strengths" {
  value     = station_shield.sector[*].strength
  sensitive = true
}

output "report" {
  value = "%{ for k, v in var.sectors }${k}=${v} %{ endfor }"
}
`

const testHCL = `mock_provider "station" {}

run "plan_only" {
  command = plan
  variables {
    sectors = { a = 150 }
  }
  expect_failures = [var.sectors]
}

run "apply" {
  assert {
    condition     = length(station_shield.sector) == 1
    error_message = "Ein Schild."
  }
}
`

func TestReadNative(t *testing.T) {
	facts := Read(map[string]string{"main.tf": mainTF, "tests/shields.tftest.hcl": testHCL})
	want := []string{
		"block:terraform", "terraform:required_version", "terraform:provider_version", "backend:http",
		"terraform:encryption", "encryption:fallback", "provider:alias", "block:variable", "variable:type",
		"variable:validation", "variable:sensitive", "variable:ephemeral", "block:locals", "meta:for_each",
		"lifecycle:create_before_destroy", "lifecycle:ignore_changes", "lifecycle:precondition", "dynamic",
		"resource:terraform_data", "function:provider", "function:provider::station::power_for",
		"data:provider", "meta:provider", "data:terraform_remote_state", "module:local", "module:for_each",
		"module:git", "module:git_ref", "module:early_eval", "block:moved", "import:for_each",
		"removed:keep", "check:data", "check:assert", "output:sensitive", "expr:splat", "expr:for",
		"expr:conditional", "expr:template_for", "function:sum", "ref:each", "ref:var", "ref:local",
		"ref:resource", "attribute:write_only",
		"file:test", "test:mock_provider", "test:run", "test:variables", "test:expect_failures",
		"test:assert", "test:command_plan",
	}
	for _, w := range want {
		if _, ok := facts[w]; !ok {
			t.Errorf("Fakt %q fehlt", w)
		}
	}
	for _, unwanted := range []string{"terraform:cloud", "file:tofu", "file:json", "provisioner:local-exec"} {
		if _, ok := facts[unwanted]; ok {
			t.Errorf("Fakt %q sollte fehlen", unwanted)
		}
	}
	ex := facts["block:moved"]
	if ex.File != "main.tf" || !strings.HasPrefix(ex.Code, "moved {") || !strings.Contains(ex.Code, "to   = module") {
		t.Errorf("Beispiel für moved: %+v", ex)
	}
	if ex := facts["lifecycle:create_before_destroy"]; !strings.HasPrefix(ex.Code, `resource "station_shield" "sector" {`) {
		t.Errorf("Beispiel für create_before_destroy: %q", ex.Code)
	}
}

func TestReadFileKinds(t *testing.T) {
	facts := Read(map[string]string{
		"main.tofu":           `resource "station_shield" "x" {}`,
		"panels.tf.json":      `{"resource": {"station_solar_array": {"a": {"capacity": 10}}}}`,
		"dev_override.tf":     `provider "station" {}`,
		"night.tfvars":        `strength = 80`,
		"crew.auto.tfvars":    `names = ["juno"]`,
		".terraform.lock.hcl": `provider "registry.opentofu.org/drift/station" {}`,
		"lib.sym.hcl":         `values { a = 1 }`,
		"broken.tf":           `resource "x" {`,
		"notes.md":            "resource",
	})
	for _, w := range []string{"file:tofu", "file:json", "file:override", "file:tfvars", "file:auto_tfvars",
		"file:lock", "file:symbols", "block:resource", "block:provider"} {
		if _, ok := facts[w]; !ok {
			t.Errorf("Fakt %q fehlt", w)
		}
	}
	if ex := facts["block:resource"]; ex.File != "main.tofu" {
		t.Errorf("Erstes Beispiel aus der ersten Datei in fester Reihenfolge erwartet, bekam %+v", ex)
	}
}

func TestClip(t *testing.T) {
	long := strings.Repeat("x\n", 30)
	if n := strings.Count(clip(long), "\n") + 1; n != MaxExampleLines {
		t.Errorf("clip: %d Zeilen", n)
	}
}
