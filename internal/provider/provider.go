// Package provider implements the Netra Terraform provider.
package provider

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netradns/terraform-provider-netra/internal/client"
)

// Ensure netraProvider satisfies the provider.Provider interface.
var _ provider.Provider = &netraProvider{}
var _ provider.ProviderWithFunctions = &netraProvider{}

type netraProvider struct{ version string }

// New returns a provider factory function.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &netraProvider{version: version} }
}

type netraProviderModel struct {
	URL   types.String `tfsdk:"url"`
	Token types.String `tfsdk:"token"`
}

func (p *netraProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "netra"
	resp.Version  = p.version
}

func (p *netraProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage DNS records in [Netra](https://netradns.com) — a multi-provider DNS management platform with approval workflows.",
		Attributes: map[string]schema.Attribute{
			"url": schema.StringAttribute{
				MarkdownDescription: "Netra base URL, e.g. `https://netra.corp.local`. Can also be set via `NETRA_URL` environment variable.",
				Optional:            true,
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "Netra admin API token. Can also be set via `NETRA_TOKEN` environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *netraProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config netraProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	url := os.Getenv("NETRA_URL")
	if !config.URL.IsNull() && !config.URL.IsUnknown() {
		url = config.URL.ValueString()
	}
	token := os.Getenv("NETRA_TOKEN")
	if !config.Token.IsNull() && !config.Token.IsUnknown() {
		token = config.Token.ValueString()
	}

	if url == "" {
		resp.Diagnostics.AddError("Missing Netra URL", "Set the url attribute or NETRA_URL environment variable.")
		return
	}
	if token == "" {
		resp.Diagnostics.AddError("Missing Netra token", "Set the token attribute or NETRA_TOKEN environment variable.")
		return
	}

	c := client.New(url, token)
	id, err := c.Health(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Cannot connect to Netra", err.Error())
		return
	}
	// Record changes (POST /api/dns/apply) need an admin token; the
	// netra_domains data source works with any role, so this is a warning.
	if id.Role != "admin" {
		resp.Diagnostics.AddWarning(
			"Netra API token is not an admin token",
			fmt.Sprintf("The token belongs to %q with the %q role. netra_dns_record needs an admin token (Settings → API Tokens); the netra_domains data source works with any role.", id.Username, id.Role),
		)
	}

	resp.DataSourceData = c
	resp.ResourceData   = c
}

func (p *netraProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewDNSRecordResource,
	}
}

func (p *netraProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewDomainsDataSource,
	}
}

func (p *netraProvider) Functions(_ context.Context) []func() function.Function {
	return nil
}
