---
subcategory: "OSPF"
page_title: "RouterOS: routeros_routing_ospf_interface_template"
description: |-
  Manages the RouterOS `/routing/ospf/interface-template` menu.
---

# Resource: routeros_routing_ospf_interface_template

Manages the RouterOS `/routing/ospf/interface-template` menu.

Needs an existing OSPF area.

## Example Usage

```terraform
resource "routeros_routing_ospf_interface_template" "interface_template_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # area = "replace-me"
  # auth_id = "replace-me"
  # auth_key = "REDACTED"
  # cost = 0
  # dead_interval = "1h"
  # hello_interval = "1h"
  # instance_id = 0
  # interfaces = "replace-me"
  # networks = "replace-me"
  # passive = false
  # prefix_list = "replace-me"
  # priority = 0
  # retransmit_interval = "1h"
  # transmit_delay = 0
  # use_bfd = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `area` - (Optional) Type: `string`. RouterOS `area`.
* `auth` - (Optional) Type: `string`. RouterOS `auth`.
* `auth_id` - (Optional) Type: `string`. RouterOS `auth-id`.
* `auth_key` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `comment` - (Optional) Type: `string`. Free-form comment.
* `cost` - (Optional) Type: `number`. RouterOS `cost`.
* `dead_interval` - (Optional) Type: `string`. RouterOS `dead-interval`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `hello_interval` - (Optional) Type: `string`. RouterOS `hello-interval`.
* `instance_id` - (Optional) Type: `number`. RouterOS `instance-id`.
* `interfaces` - (Optional) Type: `string`. RouterOS `interfaces`.
* `networks` - (Optional) Type: `string`. RouterOS `networks`.
* `passive` - (Optional) Type: `bool`. RouterOS `passive`.
* `prefix_list` - (Optional) Type: `string`. RouterOS `prefix-list`.
* `priority` - (Optional) Type: `number`. RouterOS `priority`.
* `retransmit_interval` - (Optional) Type: `string`. RouterOS `retransmit-interval`.
* `transmit_delay` - (Optional) Type: `number`. RouterOS `transmit-delay`.
* `type` - (Optional) Type: `string`. RouterOS `type`.
* `use_bfd` - (Optional) Type: `string`. RouterOS `use-bfd`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `authentication` - (Read-only) Type: `string`. RouterOS `authentication`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `network_type` - (Read-only) Type: `string`. RouterOS `network-type`.
* `vlink_neighbor_id` - (Read-only) Type: `string`. RouterOS `vlink-neighbor-id`.
* `vlink_transit_area` - (Read-only) Type: `string`. RouterOS `vlink-transit-area`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_ospf_interface_template.example '*3'

# Named router
terraform import routeros_routing_ospf_interface_template.example 'home/*3'
```
