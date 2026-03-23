package terraform

import future.keywords.in

# Required tags for all GCP resources
required_tags := {"team", "environment", "cost-center"}

# Deny resources missing required tags
deny[msg] {
    resource := input.resource_changes[_]
    resource.change.actions[_] in ["create", "update"]

    # Check resources that support labels
    resource.type in ["google_container_cluster", "google_compute_instance", "google_sql_database_instance"]

    labels := resource.change.after.resource_labels
    missing := required_tags - {tag | tag := labels[_]; labels[tag] != null}
    count(missing) > 0

    msg := sprintf(
        "Resource %q (%s) is missing required tags: %v",
        [resource.address, resource.type, missing]
    )
}

# Deny public IP assignment to GKE nodes
deny[msg] {
    resource := input.resource_changes[_]
    resource.type == "google_container_cluster"
    resource.change.actions[_] in ["create", "update"]

    not resource.change.after.private_cluster_config[_].enable_private_nodes

    msg := sprintf(
        "GKE cluster %q must have private nodes enabled (private_cluster_config.enable_private_nodes = true)",
        [resource.address]
    )
}

# Deny legacy GKE machine types
deny[msg] {
    resource := input.resource_changes[_]
    resource.type == "google_container_node_pool"
    resource.change.actions[_] in ["create", "update"]

    machine_type := resource.change.after.node_config[_].machine_type
    machine_type in ["n1-standard-1", "g1-small", "f1-micro"]

    msg := sprintf(
        "Node pool %q uses legacy/undersized machine type %q. Minimum: n2-standard-2",
        [resource.address, machine_type]
    )
}

# Warn on non-spot node pools in dev/staging (cost optimization)
warn[msg] {
    resource := input.resource_changes[_]
    resource.type == "google_container_node_pool"
    resource.change.actions[_] == "create"

    labels := resource.change.after.node_config[_].labels
    labels.environment in ["dev", "staging"]
    not resource.change.after.node_config[_].spot

    msg := sprintf(
        "Node pool %q in %q environment could use spot instances for cost savings",
        [resource.address, labels.environment]
    )
}
