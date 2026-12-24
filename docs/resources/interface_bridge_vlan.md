---
subcategory: "Bridge"
page_title: "RouterOS: routeros_interface_bridge_vlan"
description: |-
  Manages the RouterOS `/interface/bridge/vlan` menu.
---

# Resource: routeros_interface_bridge_vlan

Manages the RouterOS `/interface/bridge/vlan` menu.

## Example Usage

```terraform
resource "routeros_interface_bridge_vlan" "vlan_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # bridge = "bridge1"
  # mvrp_forbidden = "replace-me"
  # tagged = "replace-me"
  # untagged = "replace-me"
  # vlan_ids = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `bridge` - (Optional) Type: `string`. RouterOS `bridge`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `mvrp_forbidden` - (Optional) Type: `string`. RouterOS `mvrp-forbidden`.
* `tagged` - (Optional) Type: `string`. RouterOS `tagged`.
* `untagged` - (Optional) Type: `string`. RouterOS `untagged`.
* `vlan_ids` - (Optional) Type: `string`. RouterOS `vlan-ids`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `current_tagged` - (Read-only) Type: `string`. RouterOS `current-tagged`.
* `current_untagged` - (Read-only) Type: `string`. RouterOS `current-untagged`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `mvrp_attributes` - (Read-only) Type: `string`. RouterOS `mvrp-attributes`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_bridge_vlan.example '*3'

# Named router
terraform import routeros_interface_bridge_vlan.example 'home/*3'
```
