package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/ephemeral"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ provider.Provider                       = (*ezoidcProvider)(nil)
	_ provider.ProviderWithEphemeralResources = (*ezoidcProvider)(nil)
)

type ezoidcProvider struct {
	version string
}

type providerModel struct {
	Host      types.String `tfsdk:"host"`
	Token     types.String `tfsdk:"token"`
	TokenPath types.String `tfsdk:"token_path"`
}

// New returns a function that creates a new ezoidc provider.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &ezoidcProvider{
			version: version,
		}
	}
}

func (p *ezoidcProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "ezoidc"
	resp.Version = p.version
}

func (p *ezoidcProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Configure access to an ezoidc server.",
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Optional:    true,
				Description: "Base URL of the ezoidc server. Defaults to the EZOIDC_HOST environment variable, or the first audience (aud) claim of the token.",
			},
			"token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "JWT token used to authenticate with the ezoidc server. Defaults to the EZOIDC_TOKEN environment variable.",
			},
			"token_path": schema.StringAttribute{
				Optional:    true,
				Description: "Path to a file containing the JWT token. Defaults to the EZOIDC_TOKEN_PATH environment variable.",
			},
		},
	}
}

func (p *ezoidcProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.Host.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("host"), "Unknown host", "The ezoidc host must be known when configuring the provider.")
	}
	if config.Token.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Unknown token", "The ezoidc token must be known when configuring the provider.")
	}
	if config.TokenPath.IsUnknown() {
		resp.Diagnostics.AddAttributeError(path.Root("token_path"), "Unknown token path", "The ezoidc token_path must be known when configuring the provider.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	host, token, diags := resolveProviderConfig(config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	client := newAPIClient(host, token)
	resp.ResourceData = client
	resp.DataSourceData = client
	resp.EphemeralResourceData = client
}

func (p *ezoidcProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewVariablesDataSource,
	}
}

func (p *ezoidcProvider) Resources(_ context.Context) []func() resource.Resource {
	return nil
}

func (p *ezoidcProvider) EphemeralResources(_ context.Context) []func() ephemeral.EphemeralResource {
	return []func() ephemeral.EphemeralResource{
		NewVariablesEphemeralResource,
	}
}

func resolveProviderConfig(config providerModel) (string, string, diag.Diagnostics) {
	var diags diag.Diagnostics

	host := strings.TrimSpace(config.Host.ValueString())
	if host == "" {
		host = strings.TrimSpace(os.Getenv("EZOIDC_HOST"))
	}

	token := strings.TrimSpace(config.Token.ValueString())
	if token == "" {
		tokenPath := strings.TrimSpace(config.TokenPath.ValueString())
		if tokenPath == "" {
			tokenPath = strings.TrimSpace(os.Getenv("EZOIDC_TOKEN_PATH"))
		}
		if tokenPath != "" {
			raw, err := os.ReadFile(tokenPath)
			if err != nil {
				diags.AddAttributeError(
					path.Root("token_path"),
					"Failed to read token file",
					fmt.Sprintf("Unable to read token from %q: %s", tokenPath, err),
				)
				return "", "", diags
			}
			token = strings.TrimSpace(string(raw))
		}
	}
	if token == "" {
		token = strings.TrimSpace(os.Getenv("EZOIDC_TOKEN"))
	}
	if token == "" {
		diags.AddAttributeError(
			path.Root("token"),
			"Missing ezoidc token",
			"Set the provider token or token_path argument, or the EZOIDC_TOKEN or EZOIDC_TOKEN_PATH environment variable.",
		)
		return "", "", diags
	}

	if host == "" {
		audience, err := tokenAudience(token)
		if err != nil {
			diags.AddAttributeError(
				path.Root("host"),
				"Missing ezoidc host",
				fmt.Sprintf("Set the provider host argument or the EZOIDC_HOST environment variable, or ensure the token has an audience claim: %s", err),
			)
			return "", "", diags
		}
		host = audience
	}

	return host, token, diags
}

func tokenAudience(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("malformed token")
	}

	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return "", fmt.Errorf("failed to decode token payload: %w", err)
	}

	var claims struct {
		Audience json.RawMessage `json:"aud"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", fmt.Errorf("failed to parse token claims: %w", err)
	}

	if len(claims.Audience) == 0 {
		return "", fmt.Errorf("token has no audience")
	}

	var audience string
	if err := json.Unmarshal(claims.Audience, &audience); err == nil && audience != "" {
		return audience, nil
	}

	var audiences []string
	if err := json.Unmarshal(claims.Audience, &audiences); err == nil && len(audiences) > 0 && audiences[0] != "" {
		return audiences[0], nil
	}

	return "", fmt.Errorf("token has no audience")
}
