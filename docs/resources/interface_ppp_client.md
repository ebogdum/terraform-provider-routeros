---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ppp_client"
description: |-
  Manages the RouterOS `/interface/ppp-client` menu.
---

# Resource: routeros_interface_ppp_client

Manages the RouterOS `/interface/ppp-client` menu.

## Example Usage

```terraform
resource "routeros_interface_ppp_client" "ppp_client_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # allow = "replace-me"
  # default_route_distance = "replace-me"
  # dial_on_demand = "replace-me"
  # keepalive_timeout = "replace-me"
  # max_mru = "replace-me"
  # max_mtu = "replace-me"
  # mrru = "replace-me"
  # name = "tf-example"
  # password = "REDACTED"
  # profile = "replace-me"
  # remote_address = "10.99.0.1"
  # user = "myuser"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `add_default_route` - (Optional) Type: `string`. RouterOS `add-default-route`.
* `allow` - (Optional) Type: `string`. RouterOS `allow`.
* `apn` - (Optional) Type: `string`. RouterOS `apn`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `data_channel` - (Optional) Type: `string`. RouterOS `data-channel`.
* `default_route_distance` - (Optional) Type: `string`. RouterOS `default-route-distance`.
* `dial_command` - (Optional) Type: `string`. RouterOS `dial-command`.
* `dial_on_demand` - (Optional) Type: `string`. RouterOS `dial-on-demand`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `info_channel` - (Optional) Type: `string`. RouterOS `info-channel`.
* `keepalive_timeout` - (Optional) Type: `string`. RouterOS `keepalive-timeout`.
* `max_mru` - (Optional) Type: `string`. RouterOS `max-mru`.
* `max_mtu` - (Optional) Type: `string`. RouterOS `max-mtu`.
* `modem_init` - (Optional) Type: `string`. RouterOS `modem-init`.
* `mrru` - (Optional) Type: `string`. RouterOS `mrru`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `network_mode` - (Optional) Type: `string`. RouterOS `network-mode`.
* `null_modem` - (Optional) Type: `string`. RouterOS `null-modem`.
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `phone` - (Optional) Type: `string`. RouterOS `phone`.
* `pin` - (Optional, Sensitive) Type: `string`. RouterOS `pin`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `profile` - (Optional) Type: `string`. RouterOS `profile`.
* `remote_address` - (Optional) Type: `string`. RouterOS `remote-address`.
* `use_peer_dns` - (Optional) Type: `string`. RouterOS `use-peer-dns`.
* `user` - (Optional) Type: `string`. RouterOS `user`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_ppp_client.example '*3'

# Named router
terraform import routeros_interface_ppp_client.example 'home/*3'

# By name
terraform import routeros_interface_ppp_client.example 'home/my-resource-name'
```
