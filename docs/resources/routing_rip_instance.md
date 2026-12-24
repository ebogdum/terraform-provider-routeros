---
subcategory: "RIP"
page_title: "RouterOS: routeros_routing_rip_instance"
description: |-
  Manages the RouterOS `/routing/rip/instance` menu.
---

# Resource: routeros_routing_rip_instance

Manages the RouterOS `/routing/rip/instance` menu.

## Example Usage

```terraform
resource "routeros_routing_rip_instance" "instance_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # afi = "replace-me"
  # name = "tf-example"
  # originate_default = "replace-me"
  # redistribute = "replace-me"
  # route_gc_timeout = "replace-me"
  # route_timeout = "replace-me"
  # routing_table = "main"
  # update_interval = "replace-me"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `afi` - (Optional) Type: `string`. RouterOS `afi`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `in_filter_chain` - (Optional) Type: `string`. RouterOS `in-filter-chain`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `originate_default` - (Optional) Type: `string`. RouterOS `originate-default`.
* `out_filter_chain` - (Optional) Type: `string`. RouterOS `out-filter-chain`.
* `out_filter_select` - (Optional) Type: `string`. RouterOS `out-filter-select`.
* `redistribute` - (Optional) Type: `string`. RouterOS `redistribute`.
* `route_gc_timeout` - (Optional) Type: `string`. RouterOS `route-gc-timeout`.
* `route_timeout` - (Optional) Type: `string`. RouterOS `route-timeout`.
* `routing_table` - (Optional) Type: `string`. RouterOS `routing-table`.
* `update_interval` - (Optional) Type: `string`. RouterOS `update-interval`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `input_filter` - (Read-only) Type: `string`. RouterOS `input-filter`.
* `output_filter` - (Read-only) Type: `string`. RouterOS `output-filter`.
* `select_output_filter` - (Read-only) Type: `string`. RouterOS `select-output-filter`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_rip_instance.example '*3'

# Named router
terraform import routeros_routing_rip_instance.example 'home/*3'

# By name
terraform import routeros_routing_rip_instance.example 'home/my-resource-name'
```
