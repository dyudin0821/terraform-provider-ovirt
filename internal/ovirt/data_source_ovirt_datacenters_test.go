package ovirt

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestDatacentersDataSource(t *testing.T) {
	p := newProvider(newTestLogger(t))

	config := `
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_datacenters" "all" {}

		output "datacenter_ids" {
			value = data.ovirt_datacenters.all.datacenters.*.id
		}`

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check: func(s *terraform.State) error {
						datacenterIDs := s.RootModule().Outputs["datacenter_ids"].Value.([]interface{})
						if len(datacenterIDs) == 0 {
							return fmt.Errorf("no datacenters found")
						}
						return nil
					},
				},
			},
		},
	)
}
