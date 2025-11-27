package ovirt

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

func TestCDROMAttachmentResource(t *testing.T) {
	t.Parallel()
	p := newProvider(newTestLogger(t))
	clusterID := p.getTestHelper().GetClusterID()
	templateID := p.getTestHelper().GetBlankTemplateID()

	resource.Test(t, resource.TestCase{
		ProviderFactories: p.getProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(
					`
provider "ovirt" {
	mock = true
}

resource "ovirt_vm" "test" {
	cluster_id  = "%s"
	template_id = "%s"
	name        = "test-vm-cdrom"
}

resource "ovirt_cdrom_attachment" "test" {
	vm_id   = ovirt_vm.test.id
	file_id = "test-iso-file-id"
}
`,
					clusterID,
					templateID,
				),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(
						"ovirt_cdrom_attachment.test",
						"id",
						regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`),
					),
					resource.TestCheckResourceAttrSet(
						"ovirt_cdrom_attachment.test",
						"vm_id",
					),
					resource.TestCheckResourceAttr(
						"ovirt_cdrom_attachment.test",
						"file_id",
						"test-iso-file-id",
					),
				),
			},
		},
	})
}
