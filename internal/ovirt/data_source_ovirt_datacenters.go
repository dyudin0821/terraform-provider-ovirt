package ovirt

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (p *provider) datacentersDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: p.datacentersDataSourceRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Name of the datacenter to filter by. If not provided, all datacenters are returned.",
				ValidateDiagFunc: validateNonEmpty,
			},
			"fail_on_empty": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Fail if no datacenters with the given name were found.",
			},
			"datacenters": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "oVirt identifier for the datacenter",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the datacenter.",
						},
					},
				},
			},
		},
		Description: `List oVirt datacenters, optionally filtered by name.`,
	}
}

func (p *provider) datacentersDataSourceRead(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	datacenters, err := client.ListDatacenters()
	if err != nil {
		return errorToDiags("list datacenters", err)
	}

	name, hasName := data.GetOk("name")
	var result []map[string]interface{}

	for _, datacenter := range datacenters {
		if !hasName || datacenter.Name() == name.(string) {
			result = append(
				result, map[string]interface{}{
					"id":   string(datacenter.ID()),
					"name": datacenter.Name(),
				},
			)
		}
	}

	if hasName {
		data.SetId(name.(string))
	} else {
		data.SetId("all")
	}

	if err := data.Set("datacenters", result); err != nil {
		return errorToDiags("set datacenters", err)
	}

	if data.Get("fail_on_empty").(bool) && len(result) == 0 {
		nameFilter := "any"
		if hasName {
			nameFilter = name.(string)
		}
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "No datacenters found",
				Detail:   fmt.Sprintf("No datacenters with the name %s found.", nameFilter),
			},
		}
	}
	return nil
}
