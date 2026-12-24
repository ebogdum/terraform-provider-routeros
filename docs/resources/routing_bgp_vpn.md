---
subcategory: "BGP"
page_title: "RouterOS: routeros_routing_bgp_vpn"
description: |-
  Manages the RouterOS `/routing/bgp/vpn` menu.
---

# Resource: routeros_routing_bgp_vpn

Manages the RouterOS `/routing/bgp/vpn` menu.

## Example Usage

```terraform
resource "routeros_routing_bgp_vpn" "vpn_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # export_route_targets = "replace-me"
  # import_route_targets = "replace-me"
  # instance = "replace-me"
  # label_allocation_policy = ""
  # route_distinguisher = "replace-me"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `export_filter_chain` - (Optional) Type: `string`. RouterOS `export.filter-chain`.
* `export_filter_select` - (Optional) Type: `string`. RouterOS `export.filter-select`.
* `export_redistribute` - (Optional) Type: `string`. RouterOS `export.redistribute`.
* `export_route_targets` - (Optional) Type: `string`. RouterOS `export.route-targets`.
* `import_filter_chain` - (Optional) Type: `string`. RouterOS `import.filter-chain`.
* `import_route_targets` - (Optional) Type: `string`. RouterOS `import.route-targets`.
* `instance` - (Optional) Type: `string`. RouterOS `instance`.
* `label_allocation_policy` - (Optional) Type: `string`. RouterOS `label-allocation-policy`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `route_distinguisher` - (Optional) Type: `string`. RouterOS `route-distinguisher`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `export_filter` - (Read-only) Type: `string`. RouterOS `export-filter`.
* `export_select` - (Read-only) Type: `string`. RouterOS `export-select`.
* `import_filter` - (Read-only) Type: `string`. RouterOS `import-filter`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `redistribute` - (Read-only) Type: `string`. RouterOS `redistribute`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_bgp_vpn.example '*3'

# Named router
terraform import routeros_routing_bgp_vpn.example 'home/*3'

# By name
terraform import routeros_routing_bgp_vpn.example 'home/my-resource-name'
```
