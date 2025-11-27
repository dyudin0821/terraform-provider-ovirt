data "ovirt_clusters" "example" {
  name = "Default"
}

# Get all clusters
data "ovirt_clusters" "all" {}

output "cluster_ids" {
  value = [for cluster in data.ovirt_clusters.example.clusters : cluster.id]
}
