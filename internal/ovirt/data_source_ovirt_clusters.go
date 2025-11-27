package ovirt

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (p *provider) clustersDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: p.clustersDataSourceRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Name of the cluster to filter by. If not provided, all clusters are returned.",
				ValidateDiagFunc: validateNonEmpty,
			},
			"fail_on_empty": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Fail if no clusters with the given name were found.",
			},
			"clusters": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "oVirt identifier for the cluster",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the cluster.",
						},
					},
				},
			},
		},
		Description: `List oVirt clusters, optionally filtered by name.`,
	}
}

func (p *provider) clustersDataSourceRead(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	clusters, err := client.ListClusters()
	if err != nil {
		return errorToDiags("list clusters", err)
	}

	name, hasName := data.GetOk("name")
	var result []map[string]interface{}

	for _, cluster := range clusters {
		if !hasName || cluster.Name() == name.(string) {
			result = append(
				result, map[string]interface{}{
					"id":   string(cluster.ID()),
					"name": cluster.Name(),
				},
			)
		}
	}

	if hasName {
		data.SetId(name.(string))
	} else {
		data.SetId("all")
	}

	if err := data.Set("clusters", result); err != nil {
		return errorToDiags("set clusters", err)
	}

	if data.Get("fail_on_empty").(bool) && len(result) == 0 {
		nameFilter := "any"
		if hasName {
			nameFilter = name.(string)
		}
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "No clusters found",
				Detail:   fmt.Sprintf("No clusters with the name %s found.", nameFilter),
			},
		}
	}
	return nil
}
