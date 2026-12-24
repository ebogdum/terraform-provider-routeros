---
subcategory: "Firewall"
page_title: "RouterOS: routeros_ip_firewall_layer7_protocol"
description: |-
  Manages the RouterOS `/ip/firewall/layer7-protocol` menu.
---

# Resource: routeros_ip_firewall_layer7_protocol

Manages the RouterOS `/ip/firewall/layer7-protocol` menu.

Names must be unique.

## Example Usage

```terraform
resource "routeros_ip_firewall_layer7_protocol" "layer7_protocol_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `regexp` - (Optional) Type: `string`. RouterOS `regexp`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_firewall_layer7_protocol.example '*3'

# Named router
terraform import routeros_ip_firewall_layer7_protocol.example 'home/*3'

# By name
terraform import routeros_ip_firewall_layer7_protocol.example 'home/my-resource-name'
```
