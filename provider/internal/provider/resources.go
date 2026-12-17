package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/NickSchmahl/drift/provider/internal/client"
)

var replace = []planmodifier.String{stringplanmodifier.RequiresReplace()}

// moduleAttr is the "module" attribute that attaches panels and shields to a module.
func moduleAttr(what string) schema.StringAttribute {
	return schema.StringAttribute{
		Required:      true,
		Description:   "ID des Moduls, an dem " + what + " hängt, z. B. station_module.habitat.id. Ändern heißt neu bauen.",
		PlanModifiers: replace,
	}
}

// --- station_module ---

type moduleModel struct {
	ID     types.String `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	Health types.Int64  `tfsdk:"health"`
	Status types.String `tfsdk:"status"`
	Kind   types.String `tfsdk:"kind"`
	Parent types.String `tfsdk:"parent"`
	Port   types.String `tfsdk:"port"`
}

func (m *moduleModel) id() string { return m.ID.ValueString() }

func (m *moduleModel) input() client.Input {
	return client.Input{Name: m.Name.ValueString(), ModuleKind: m.Kind.ValueString(),
		ParentID: m.Parent.ValueString(), Port: m.Port.ValueString()}
}

func (m *moduleModel) fill(o *client.Object) {
	m.ID, m.Name = types.StringValue(o.ID), types.StringValue(o.Name)
	m.Health, m.Status = types.Int64Value(o.Health), types.StringValue(o.Status)
	m.Kind = types.StringValue(o.ModuleKind)
	m.Parent, m.Port = optionalString(o.ParentID), optionalString(o.Port)
}

func newModuleResource() resource.Resource {
	return &objectResource[moduleModel, *moduleModel]{spec: spec{
		typeName:    "module",
		collection:  "modules",
		label:       "Modul",
		description: "Ein Modul der Station: Habitat, Labor, Dock, Lager oder Rechenzentrum. Dockt an einem Andockpunkt eines anderen Moduls an.",
		fields:      map[string]string{"module_kind": "kind", "parent_id": "parent", "port": "port"},
		attributes: map[string]schema.Attribute{
			"kind": schema.StringAttribute{
				Required:      true,
				Description:   "habitat, lab, dock, storage oder datacenter.",
				PlanModifiers: replace,
				Validators:    []validator.String{stringvalidator.OneOf("habitat", "lab", "dock", "storage", "datacenter")},
			},
			"parent": schema.StringAttribute{
				Optional:      true,
				Description:   "ID des Moduls, an dem dieses andockt. Zusammen mit port.",
				PlanModifiers: replace,
				Validators:    []validator.String{stringvalidator.AlsoRequires(path.MatchRoot("port"))},
			},
			"port": schema.StringAttribute{
				Optional:      true,
				Description:   "Andockpunkt am Elternmodul: north, east, south oder west.",
				PlanModifiers: replace,
				Validators: []validator.String{
					stringvalidator.OneOf("north", "east", "south", "west"),
					stringvalidator.AlsoRequires(path.MatchRoot("parent")),
				},
			},
		},
	}}
}

// --- station_solar_array ---

type solarArrayModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Health   types.Int64  `tfsdk:"health"`
	Status   types.String `tfsdk:"status"`
	Module   types.String `tfsdk:"module"`
	Capacity types.Int64  `tfsdk:"capacity"`
}

func (m *solarArrayModel) id() string { return m.ID.ValueString() }

func (m *solarArrayModel) input() client.Input {
	return client.Input{Name: m.Name.ValueString(), ModuleID: m.Module.ValueString(), Capacity: m.Capacity.ValueInt64()}
}

func (m *solarArrayModel) fill(o *client.Object) {
	m.ID, m.Name = types.StringValue(o.ID), types.StringValue(o.Name)
	m.Health, m.Status = types.Int64Value(o.Health), types.StringValue(o.Status)
	m.Module, m.Capacity = types.StringValue(o.ModuleID), types.Int64Value(o.Capacity)
}

func newSolarArrayResource() resource.Resource {
	return &objectResource[solarArrayModel, *solarArrayModel]{spec: spec{
		typeName:    "solar_array",
		collection:  "solar-arrays",
		label:       "Solarpanel",
		description: "Ein Solarpanel. Erzeugt Energie für Schilde und andere Verbraucher; beschädigt erzeugt es weniger.",
		fields:      map[string]string{"module_id": "module", "capacity": "capacity"},
		attributes: map[string]schema.Attribute{
			"module": moduleAttr("das Panel"),
			"capacity": schema.Int64Attribute{
				Required:    true,
				Description: "Energie bei voller Gesundheit, 1 bis 100.",
				Validators:  []validator.Int64{int64validator.Between(1, 100)},
			},
		},
	}}
}

// --- station_shield ---

type shieldModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Health   types.Int64  `tfsdk:"health"`
	Status   types.String `tfsdk:"status"`
	Module   types.String `tfsdk:"module"`
	Strength types.Int64  `tfsdk:"strength"`
}

func (m *shieldModel) id() string { return m.ID.ValueString() }

func (m *shieldModel) input() client.Input {
	return client.Input{Name: m.Name.ValueString(), ModuleID: m.Module.ValueString(), Strength: m.Strength.ValueInt64()}
}

func (m *shieldModel) fill(o *client.Object) {
	m.ID, m.Name = types.StringValue(o.ID), types.StringValue(o.Name)
	m.Health, m.Status = types.Int64Value(o.Health), types.StringValue(o.Status)
	m.Module, m.Strength = types.StringValue(o.ModuleID), types.Int64Value(o.Strength)
}

func newShieldResource() resource.Resource {
	return &objectResource[shieldModel, *shieldModel]{spec: spec{
		typeName:    "shield",
		collection:  "shields",
		label:       "Schild",
		description: "Ein Schild. Fängt Meteoriten ab, die das Modul oder daran hängende Panels treffen würden. Braucht Energie: Stärke / 2.",
		fields:      map[string]string{"module_id": "module", "strength": "strength"},
		attributes: map[string]schema.Attribute{
			"module": moduleAttr("der Schild"),
			"strength": schema.Int64Attribute{
				Required:    true,
				Description: "Stärke 1 bis 100. Verbraucht Stärke / 2 Energie (aufgerundet).",
				Validators:  []validator.Int64{int64validator.Between(1, 100)},
			},
		},
	}}
}
