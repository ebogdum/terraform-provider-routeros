---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_lte_apn"
description: |-
  Manages the RouterOS `/interface/lte/apn` menu.
---

# Resource: routeros_interface_lte_apn

Manages the RouterOS `/interface/lte/apn` menu.

## Example Usage

```terraform
resource "routeros_interface_lte_apn" "apn_example" {
  # router = "my-router"  # which router to target; omit for the default
  apn = "internet"
  name = "tf-example"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # add_default_route = false
  # authentication = "replace-me"
  # default_route_distance = 0
  # ip_type = "replace-me"
  # use_network_apn = false
  # use_peer_dns = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `add_default_route` - (Optional) Type: `bool`. RouterOS `add-default-route`.
* `apn` - (Required) Type: `string`. RouterOS `apn`.
* `authentication` - (Optional) Type: `string`. RouterOS `authentication`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `default_route_distance` - (Optional) Type: `number`. RouterOS `default-route-distance`.
* `ip_type` - (Optional) Type: `string`. RouterOS `ip-type`.
* `ipv6_interface` - (Optional) Type: `string`. RouterOS `ipv6-interface`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `passthrough_interface` - (Optional) Type: `string`. RouterOS `passthrough-interface`.
* `passthrough_mac` - (Optional) Type: `string`. RouterOS `passthrough-mac`.
* `passthrough_subnet_size` - (Optional) Type: `string`. RouterOS `passthrough-subnet-size`.
* `password` - (Optional, Sensitive) Type: `string`. RouterOS `password`. **Sensitive.**
* `use_network_apn` - (Optional) Type: `bool`. RouterOS `use-network-apn`.
* `use_peer_dns` - (Optional) Type: `bool`. RouterOS `use-peer-dns`.
* `user` - (Optional) Type: `string`. RouterOS `user`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_lte_apn.example '*3'

# Named router
terraform import routeros_interface_lte_apn.example 'home/*3'

# By name
terraform import routeros_interface_lte_apn.example 'home/my-resource-name'
```
