package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = (*variablesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*variablesDataSource)(nil)
)

type variablesDataSource struct {
	client *apiClient
}

// NewVariablesDataSource returns a new ezoidc_variables data source.
func NewVariablesDataSource() datasource.DataSource {
	return &variablesDataSource{}
}

func (d *variablesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_variables"
}

func (d *variablesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches variables from an ezoidc server.",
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

func (d *variablesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	client, diags := configureClient(req.ProviderData)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	d.client = client
}

func (d *variablesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model variablesModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	values, exports, diags := fetchVariables(ctx, d.client, model.Params)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	model.Values = values
	model.Exports = exports

	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
