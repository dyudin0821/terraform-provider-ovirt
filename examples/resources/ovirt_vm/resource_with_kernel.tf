# Example of VM with custom kernel parameters (Linux only)
data "ovirt_blank_template" "blank" {
}

resource "ovirt_vm" "linux_with_custom_kernel" {
  name        = "linux-vm-custom-kernel"
  comment     = "VM with custom kernel parameters"
  cluster_id  = var.cluster_id
  template_id = data.ovirt_blank_template.blank.id
  os_type     = "rhel_8x64"
  
  # Boot configuration with custom kernel parameters for Linux VMs
  boot {
    devices        = ["hd", "cdrom", "network"]
    kernel_cmdline = "console=ttyS0 quiet"
    kernel_path    = "iso://vmlinuz-3.10.0-514.6.1.el7.x86_64"
    initrd_path    = "iso://initramfs-3.10.0-514.6.1.el7.x86_64.img"
  }
}
