package ovirt

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (p *provider) networksDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: p.networksDataSourceRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Name of the network to filter by. If not provided, all networks are returned.",
				ValidateDiagFunc: validateNonEmpty,
			},
			"fail_on_empty": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Fail if no networks with the given name were found.",
			},
			"networks": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "oVirt identifier for the network",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the network.",
						},
					},
				},
			},
		},
		Description: `List oVirt networks, optionally filtered by name.`,
	}
}

func (p *provider) networksDataSourceRead(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	networks, err := client.ListNetworks()
	if err != nil {
		return errorToDiags("list networks", err)
	}

	name, hasName := data.GetOk("name")
	var result []map[string]interface{}

	for _, network := range networks {
		if !hasName || network.Name() == name.(string) {
			result = append(
				result, map[string]interface{}{
					"id":   string(network.ID()),
					"name": network.Name(),
				},
			)
		}
	}

	if hasName {
		data.SetId(name.(string))
	} else {
		data.SetId("all")
	}

	if err := data.Set("networks", result); err != nil {
		return errorToDiags("set networks", err)
	}

	if data.Get("fail_on_empty").(bool) && len(result) == 0 {
		nameFilter := "any"
		if hasName {
			nameFilter = name.(string)
		}
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "No networks found",
				Detail:   fmt.Sprintf("No networks with the name %s found.", nameFilter),
			},
		}
	}
	return nil
}
