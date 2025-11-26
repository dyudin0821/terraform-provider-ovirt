data "ovirt_blank_template" "blank" {
}

resource "ovirt_vm" "test" {
  name        = random_string.vm_name.result
  comment     = "Hello world!"
  cluster_id  = var.cluster_id
  template_id = data.ovirt_blank_template.blank.id
  
  # Boot configuration (optional)
  boot {
    # Ordered list of boot devices (max 3)
    # Valid values: "hd", "cdrom", "network"
    devices = ["hd", "network"]
  }
}