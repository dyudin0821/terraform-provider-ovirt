# Example: VM with CDROM attachment for ISO boot
data "ovirt_blank_template" "blank" {
}

resource "ovirt_vm" "vm_with_cdrom" {
  name        = "vm-with-iso"
  comment     = "VM with CDROM/ISO attachment"
  cluster_id  = var.cluster_id
  template_id = data.ovirt_blank_template.blank.id
  
  # Boot from CDROM first, then hard disk
  boot {
    devices = ["cdrom", "hd"]
  }
}

# Attach an ISO file to the VM's CDROM
resource "ovirt_cdrom_attachment" "installation_media" {
  vm_id   = ovirt_vm.vm_with_cdrom.id
  file_id = "your-iso-file-id"  # ID of the ISO file in your storage domain
}
