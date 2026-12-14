package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/netradns/terraform-provider-netra/internal/client"
)

var _ datasource.DataSource = &domainsDataSource{}

// NewDomainsDataSource returns a new netra_domains data source.
func NewDomainsDataSource() datasource.DataSource { return &domainsDataSource{} }

type domainsDataSource struct{ client *client.Client }

type domainsDataSourceModel struct {
	Domains []domainModel `tfsdk:"domains"`
}

type domainModel struct {
	ID      types.Int64  `tfsdk:"id"`
	Name    types.String `tfsdk:"name"`
	Server  types.String `tfsdk:"server"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

func (d *domainsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domains"
}

func (d *domainsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all DNS zones managed by Netra. Useful for validating domain names before creating records.",
		Attributes: map[string]schema.Attribute{
			"domains": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":      schema.Int64Attribute{Computed: true, MarkdownDescription: "Domain ID."},
						"name":    schema.StringAttribute{Computed: true, MarkdownDescription: "Zone name, e.g. `corp.local`."},
						"server":  schema.StringAttribute{Computed: true, MarkdownDescription: "DNS server name assigned to this zone."},
						"enabled": schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the zone is enabled."},
					},
				},
			},
		},
	}
}

func (d *domainsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *domainsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	domains, err := d.client.ListDomains(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Failed to list domains", err.Error())
		return
	}

	// An empty list, not null, when Netra has no domains, so expressions
	// such as length(data.netra_domains.all.domains) keep working.
	state := domainsDataSourceModel{Domains: []domainModel{}}
	for _, dom := range domains {
		state.Domains = append(state.Domains, domainModel{
			ID:      types.Int64Value(int64(dom.ID)),
			Name:    types.StringValue(dom.Name),
			Server:  types.StringValue(dom.ServerName),
			Enabled: types.BoolValue(dom.Enabled == 1),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
