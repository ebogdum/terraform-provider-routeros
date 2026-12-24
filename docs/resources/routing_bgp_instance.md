---
subcategory: "BGP"
page_title: "RouterOS: routeros_routing_bgp_instance"
description: |-
  Manages the RouterOS `/routing/bgp/instance` menu.
---

# Resource: routeros_routing_bgp_instance

Manages the RouterOS `/routing/bgp/instance` menu.

## Example Usage

```terraform
resource "routeros_routing_bgp_instance" "instance_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # as = "replace-me"
  # cluster_id = "replace-me"
  # name = "tf-example"
  # router_id = "replace-me"
  # routing_table = "main"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `as` - (Optional) Type: `string`. RouterOS `as`.
* `cluster_id` - (Optional) Type: `string`. RouterOS `cluster-id`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `ignore_as_path_len` - (Optional) Type: `string`. RouterOS `ignore-as-path-len`.
* `multipath` - (Optional) Type: `string`. RouterOS `multipath`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `router_id` - (Optional) Type: `string`. RouterOS `router-id`.
* `routing_table` - (Optional) Type: `string`. RouterOS `routing-table`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `ignore_as_path` - (Read-only) Type: `string`. RouterOS `ignore-as-path`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_bgp_instance.example '*3'

# Named router
terraform import routeros_routing_bgp_instance.example 'home/*3'

# By name
terraform import routeros_routing_bgp_instance.example 'home/my-resource-name'
```
