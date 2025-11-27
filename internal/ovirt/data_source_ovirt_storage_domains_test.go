package ovirt

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestStorageDomainsDataSource(t *testing.T) {
	p := newProvider(newTestLogger(t))

	config := `
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_storage_domains" "all" {}

		output "storage_domain_ids" {
			value = data.ovirt_storage_domains.all.storage_domains.*.id
		}`

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check: func(s *terraform.State) error {
						storageDomainIDs := s.RootModule().Outputs["storage_domain_ids"].Value.([]interface{})
						if len(storageDomainIDs) == 0 {
							return fmt.Errorf("no storage domains found")
						}
						return nil
					},
				},
			},
		},
	)
}
