---
subcategory: "Bridge"
page_title: "RouterOS: routeros_interface_bridge_msti"
description: |-
  Manages the RouterOS `/interface/bridge/msti` menu.
---

# Resource: routeros_interface_bridge_msti

Manages the RouterOS `/interface/bridge/msti` menu.

## Example Usage

```terraform
resource "routeros_interface_bridge_msti" "msti_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # bridge = "bridge1"
  # identifier = 0
  # priority = 32768
  # vlan_mapping = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `bridge` - (Optional) Type: `string`. RouterOS `bridge`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `identifier` - (Optional) Type: `number`. RouterOS `identifier`.
* `priority` - (Optional) Type: `number`. RouterOS `priority`.
* `vlan_mapping` - (Optional) Type: `string`. RouterOS `vlan-mapping`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `status` - (Read-only) Type: `number`. RouterOS `status`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_bridge_msti.example '*3'

# Named router
terraform import routeros_interface_bridge_msti.example 'home/*3'
```
