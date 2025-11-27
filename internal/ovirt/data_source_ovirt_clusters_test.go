package ovirt

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestClustersDataSource(t *testing.T) {
	p := newProvider(newTestLogger(t))

	config := `
		provider "ovirt" {
			mock = true
		}
		
		data "ovirt_clusters" "all" {}

		output "cluster_ids" {
			value = data.ovirt_clusters.all.clusters.*.id
		}`

	resource.UnitTest(
		t, resource.TestCase{
			ProviderFactories: p.getProviderFactories(),
			Steps: []resource.TestStep{
				{
					Config: config,
					Check: func(s *terraform.State) error {
						clusterIDs := s.RootModule().Outputs["cluster_ids"].Value.([]interface{})
						if len(clusterIDs) == 0 {
							return fmt.Errorf("no clusters found")
						}
						return nil
					},
				},
			},
		},
	)
}
