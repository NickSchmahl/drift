package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/NickSchmahl/drift/provider/internal/client"
)

// model is implemented by the Go structs that mirror a resource's schema.
type model interface {
	input() client.Input
	fill(o *client.Object)
	id() string
}

// spec describes one resource type. All station resources share the same life cycle.
type spec struct {
	typeName    string // suffix after "station_"
	collection  string // world API path
	label       string // German name for messages
	description string
	attributes  map[string]schema.Attribute
	// fields maps world API field names to attribute names, for diagnostics on the right line.
	fields map[string]string
	// ready, if set, waits after building until the object is ready. A non-empty result is a warning.
	ready func(ctx context.Context, c *client.Client, collection string, o *client.Object) (*client.Object, string)
}

// objectResource implements resource.Resource for any station object type.
type objectResource[T any, PT interface {
	*T
	model
}] struct {
	spec   spec
	client *client.Client
}

var (
	_ resource.ResourceWithConfigure   = &objectResource[moduleModel, *moduleModel]{}
	_ resource.ResourceWithImportState = &objectResource[moduleModel, *moduleModel]{}
)

func (r *objectResource[T, PT]) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.spec.typeName
}

func (r *objectResource[T, PT]) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:      true,
			Description:   "ID in der Welt, z. B. shd-1.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"name": schema.StringAttribute{
			Optional:      true,
			Computed:      true,
			Description:   "Anzeigename in Welt und Logbuch. Ohne Angabe die ID.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"health": schema.Int64Attribute{
			Computed:    true,
			Description: "Zustand in Prozent. Sinkt bei Treffern; bei 0 ist das Objekt verloren.",
		},
		"status": schema.StringAttribute{
			Computed:    true,
			Description: "online, damaged, unpowered oder starting (Mk2-Schild läuft an).",
		},
	}
	for k, v := range r.spec.attributes {
		attrs[k] = v
	}
	resp.Schema = schema.Schema{Description: r.spec.description, Attributes: attrs}
}

func (r *objectResource[T, PT]) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Interner Fehler", fmt.Sprintf("unerwartete Provider-Daten %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *objectResource[T, PT]) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m PT = new(T)
	resp.Diagnostics.Append(req.Plan.Get(ctx, m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	o, err := r.client.Create(ctx, r.spec.collection, m.input())
	if err != nil {
		r.addError(&resp.Diagnostics, "Bauen", err)
		return
	}
	if r.spec.ready != nil {
		var warning string
		if o, warning = r.spec.ready(ctx, r.client, r.spec.collection, o); warning != "" {
			resp.Diagnostics.AddWarning(r.spec.label+" noch nicht bereit", warning)
		}
	}
	m.fill(o)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *objectResource[T, PT]) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m PT = new(T)
	resp.Diagnostics.Append(req.State.Get(ctx, m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	o, err := r.client.Get(ctx, r.spec.collection, m.id())
	if client.IsNotFound(err) {
		// Gone from the world, e.g. destroyed by a meteor. OpenTofu plans to build it again.
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		r.addError(&resp.Diagnostics, "Lesen", err)
		return
	}
	m.fill(o)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *objectResource[T, PT]) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan PT = new(T)
	var state PT = new(T)
	resp.Diagnostics.Append(req.Plan.Get(ctx, plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	o, err := r.client.Update(ctx, r.spec.collection, state.id(), plan.input())
	if err != nil {
		r.addError(&resp.Diagnostics, "Umbauen", err)
		return
	}
	plan.fill(o)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *objectResource[T, PT]) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m PT = new(T)
	resp.Diagnostics.Append(req.State.Get(ctx, m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, r.spec.collection, m.id()); err != nil && !client.IsNotFound(err) {
		r.addError(&resp.Diagnostics, "Abbauen", err)
	}
}

// ImportState takes over an existing object, e.g. one the previous crew built by hand.
// From then on the world counts it as declared in code.
func (r *objectResource[T, PT]) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, err := r.client.Get(ctx, r.spec.collection, req.ID); err != nil {
		if client.IsNotFound(err) {
			resp.Diagnostics.AddError("Nichts zu importieren",
				fmt.Sprintf("Es gibt kein %s mit der ID %q. Die IDs stehen in der Welt, z. B. mod-1, sol-1, shd-1.", r.spec.label, req.ID))
			return
		}
		r.addError(&resp.Diagnostics, "Importieren", err)
		return
	}
	if _, err := r.client.Adopt(ctx, req.ID); err != nil {
		r.addError(&resp.Diagnostics, "Importieren", err)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// addError turns a world API error into a diagnostic, on the attribute it concerns where possible.
func (r *objectResource[T, PT]) addError(diags *diag.Diagnostics, action string, err error) {
	var e *client.APIError
	if !errors.As(err, &e) {
		diags.AddError(action+" fehlgeschlagen", err.Error())
		return
	}
	if attr, ok := r.spec.fields[e.Field]; ok {
		diags.AddAttributeError(path.Root(attr), e.Summary, e.Detail)
		return
	}
	if e.Field == "name" {
		diags.AddAttributeError(path.Root("name"), e.Summary, e.Detail)
		return
	}
	diags.AddError(e.Summary, e.Detail)
}

// --- helpers for models ---

func optionalString(s string) types.String {
	if s == "" {
		return types.StringNull()
	}
	return types.StringValue(s)
}
