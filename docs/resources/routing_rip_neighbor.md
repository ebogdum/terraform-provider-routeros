---
subcategory: "RIP"
page_title: "RouterOS: routeros_routing_rip_neighbor"
description: |-
  Manages the RouterOS `/routing/rip/neighbor` menu.
---

# Resource: routeros_routing_rip_neighbor

Manages the RouterOS `/routing/rip/neighbor` menu.

Read-only: RouterOS creates these rows itself, so they can only be imported.

## Example Usage

```terraform
resource "routeros_routing_rip_neighbor" "neighbor_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # instance = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `instance` - (Optional) Type: `string`. RouterOS `instance`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_rip_neighbor.example '*3'

# Named router
terraform import routeros_routing_rip_neighbor.example 'home/*3'
```
