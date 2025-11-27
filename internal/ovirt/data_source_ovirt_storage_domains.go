package ovirt

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func (p *provider) storageDomainsDataSource() *schema.Resource {
	return &schema.Resource{
		ReadContext: p.storageDomainsDataSourceRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:             schema.TypeString,
				Optional:         true,
				Description:      "Name of the storage domain to filter by. If not provided, all storage domains are returned.",
				ValidateDiagFunc: validateNonEmpty,
			},
			"fail_on_empty": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Fail if no storage domains with the given name were found.",
			},
			"storage_domains": {
				Type:     schema.TypeList,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "oVirt identifier for the storage domain",
						},
						"name": {
							Type:        schema.TypeString,
							Computed:    true,
							Description: "Name of the storage domain.",
						},
					},
				},
			},
		},
		Description: `List oVirt storage domains, optionally filtered by name.`,
	}
}

func (p *provider) storageDomainsDataSourceRead(
	ctx context.Context,
	data *schema.ResourceData,
	_ interface{},
) diag.Diagnostics {
	client := p.client.WithContext(ctx)
	storageDomains, err := client.ListStorageDomains()
	if err != nil {
		return errorToDiags("list storage domains", err)
	}

	name, hasName := data.GetOk("name")
	var result []map[string]interface{}

	for _, storageDomain := range storageDomains {
		if !hasName || storageDomain.Name() == name.(string) {
			result = append(
				result, map[string]interface{}{
					"id":   string(storageDomain.ID()),
					"name": storageDomain.Name(),
				},
			)
		}
	}

	if hasName {
		data.SetId(name.(string))
	} else {
		data.SetId("all")
	}

	if err := data.Set("storage_domains", result); err != nil {
		return errorToDiags("set storage_domains", err)
	}

	if data.Get("fail_on_empty").(bool) && len(result) == 0 {
		nameFilter := "any"
		if hasName {
			nameFilter = name.(string)
		}
		return diag.Diagnostics{
			diag.Diagnostic{
				Severity: diag.Error,
				Summary:  "No storage domains found",
				Detail:   fmt.Sprintf("No storage domains with the name %s found.", nameFilter),
			},
		}
	}
	return nil
}
