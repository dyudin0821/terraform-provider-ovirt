# Complete example: VM with CDROM, custom kernel, and boot order
data "ovirt_blank_template" "blank" {
}

resource "ovirt_vm" "complete_example" {
  name        = "complete-vm-example"
  comment     = "VM with all boot features"
  cluster_id  = var.cluster_id
  template_id = data.ovirt_blank_template.blank.id
  os_type     = "rhel_8x64"
  
  # Complete boot configuration with all options
  boot {
    # Boot order: CDROM first (for installation), then HDD, then network (PXE)
    devices = ["cdrom", "hd", "network"]
    
    # Custom kernel parameters (Linux only)
    # These are optional and only used for Linux VMs with custom kernels
    kernel_cmdline = "console=ttyS0,115200n8 quiet splash"
    kernel_path    = "iso://vmlinuz-5.14.0-162.6.1.el9_1.x86_64"
    initrd_path    = "iso://initramfs-5.14.0-162.6.1.el9_1.el9_1.x86_64.img"
  }
}

# Attach installation ISO to CDROM
resource "ovirt_cdrom_attachment" "installation_iso" {
  vm_id   = ovirt_vm.complete_example.id
  file_id = var.installation_iso_id
}

# After installation, you can change the ISO or eject it by updating file_id
# To eject: set file_id to empty string or destroy the resource
