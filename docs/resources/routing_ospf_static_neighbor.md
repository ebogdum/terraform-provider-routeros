---
subcategory: "OSPF"
page_title: "RouterOS: routeros_routing_ospf_static_neighbor"
description: |-
  Manages the RouterOS `/routing/ospf/static-neighbor` menu.
---

# Resource: routeros_routing_ospf_static_neighbor

Manages the RouterOS `/routing/ospf/static-neighbor` menu.

Needs an existing OSPF area.

## Example Usage

```terraform
resource "routeros_routing_ospf_static_neighbor" "static_neighbor_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # area = "replace-me"
  # instance_id = 0
  # poll_interval = "1h"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `area` - (Optional) Type: `string`. RouterOS `area`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `instance_id` - (Optional) Type: `number`. RouterOS `instance-id`.
* `poll_interval` - (Optional) Type: `string`. RouterOS `poll-interval`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_ospf_static_neighbor.example '*3'

# Named router
terraform import routeros_routing_ospf_static_neighbor.example 'home/*3'
```
