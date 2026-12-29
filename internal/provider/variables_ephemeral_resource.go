package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ ephemeral.EphemeralResource              = (*variablesEphemeralResource)(nil)
	_ ephemeral.EphemeralResourceWithConfigure = (*variablesEphemeralResource)(nil)
)

type variablesEphemeralResource struct {
	client *apiClient
}

// NewVariablesEphemeralResource returns a new ezoidc_variables ephemeral resource.
func NewVariablesEphemeralResource() ephemeral.EphemeralResource {
	return &variablesEphemeralResource{}
}

func (e *variablesEphemeralResource) Metadata(_ context.Context, req ephemeral.MetadataRequest, resp *ephemeral.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_variables"
}

func (e *variablesEphemeralResource) Schema(_ context.Context, _ ephemeral.SchemaRequest, resp *ephemeral.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches variables from an ezoidc server without storing them in Terraform state.",
		Attributes: map[string]schema.Attribute{
			"params": schema.MapAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: attrParamsDescription,
			},
			"values": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Sensitive:   true,
				Description: attrValuesDescription,
			},
			"exports": schema.MapAttribute{
				ElementType: types.StringType,
				Computed:    true,
				Sensitive:   true,
				Description: attrExportsDescription,
			},
		},
	}
}

func (e *variablesEphemeralResource) Configure(_ context.Context, req ephemeral.ConfigureRequest, resp *ephemeral.ConfigureResponse) {
	client, diags := configureClient(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	e.client = client
}

func (e *variablesEphemeralResource) Open(ctx context.Context, req ephemeral.OpenRequest, resp *ephemeral.OpenResponse) {
	var model variablesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	values, exports, diags := fetchVariables(ctx, e.client, model.Params)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Values = values
	model.Exports = exports

	resp.Diagnostics.Append(resp.Result.Set(ctx, &model)...)
}
