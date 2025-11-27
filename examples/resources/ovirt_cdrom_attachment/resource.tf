resource "ovirt_vm" "example" {
  cluster_id  = "your-cluster-id"
  template_id = "your-template-id"
  name        = "example-vm"
}

resource "ovirt_cdrom_attachment" "example" {
  vm_id   = ovirt_vm.example.id
  file_id = "your-iso-file-id"
}
