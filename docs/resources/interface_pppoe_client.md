---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_pppoe_client"
description: |-
  Manages the RouterOS `/interface/pppoe-client` menu.
---

# Resource: routeros_interface_pppoe_client

Manages the RouterOS `/interface/pppoe-client` menu.

Set `interface` to the interface it dials out on.

## Example Usage

```terraform
resource "routeros_interface_pppoe_client" "pppoe_client_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # ac_name = "replace-me"
  # add_default_route = "replace-me"
  # allow = "replace-me"
  # default_route_distance = "replace-me"
  # dial_on_demand = "replace-me"
  # interface = "ether1"
  # keepalive_timeout = "replace-me"
  # max_mru = "replace-me"
  # max_mtu = "replace-me"
  # mrru = "replace-me"
  # name = "tf-example"
  # password = "REDACTED"
  # profile = "replace-me"
  # service_name = "replace-me"
  # use_peer_dns = "replace-me"
  # user = "myuser"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `ac_name` - (Optional) Type: `string`. RouterOS `ac-name`.
* `add_default_route` - (Optional) Type: `string`. RouterOS `add-default-route`.
* `allow` - (Optional) Type: `string`. RouterOS `allow`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `default_route_distance` - (Optional) Type: `string`. RouterOS `default-route-distance`.
* `dial_on_demand` - (Optional) Type: `string`. RouterOS `dial-on-demand`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `host_uniq` - (Optional) Type: `string`. RouterOS `host-uniq`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `keepalive_timeout` - (Optional) Type: `string`. RouterOS `keepalive-timeout`.
* `max_mru` - (Optional) Type: `string`. RouterOS `max-mru`.
* `max_mtu` - (Optional) Type: `string`. RouterOS `max-mtu`.
* `mrru` - (Optional) Type: `string`. RouterOS `mrru`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `profile` - (Optional) Type: `string`. RouterOS `profile`.
* `service_name` - (Optional) Type: `string`. RouterOS `service-name`.
* `use_peer_dns` - (Optional) Type: `string`. RouterOS `use-peer-dns`.
* `user` - (Optional) Type: `string`. RouterOS `user`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_pppoe_client.example '*3'

# Named router
terraform import routeros_interface_pppoe_client.example 'home/*3'

# By name
terraform import routeros_interface_pppoe_client.example 'home/my-resource-name'
```
