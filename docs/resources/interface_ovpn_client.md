---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ovpn_client"
description: |-
  Manages the RouterOS `/interface/ovpn-client` menu.
---

# Resource: routeros_interface_ovpn_client

Manages the RouterOS `/interface/ovpn-client` menu.

## Example Usage

```terraform
resource "routeros_interface_ovpn_client" "ovpn_client_example" {
  # router = "my-router"  # which router to target; omit for the default
  connect_to = "127.0.0.1"
  name = "tf-example"
  user = "myuser"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # certificate = "replace-me"
  # cipher = "replace-me"
  # mac_address = "10.99.0.0/24"
  # max_mtu = "replace-me"
  # mode = "replace-me"
  # password = "REDACTED"
  # profile = "replace-me"
  # verify_server_certificate = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `add_default_route` - (Optional) Type: `string`. RouterOS `add-default-route`.
* `auth` - (Optional) Type: `string`. RouterOS `auth`.
* `certificate` - (Optional) Type: `string`. RouterOS `certificate`.
* `cipher` - (Optional) Type: `string`. RouterOS `cipher`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `connect_to` - (Required) Type: `string`. RouterOS `connect-to`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `disconnect_notify` - (Optional) Type: `string`. RouterOS `disconnect-notify`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `max_mtu` - (Optional) Type: `string`. RouterOS `max-mtu`.
* `mode` - (Optional) Type: `string`. RouterOS `mode`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `profile` - (Optional) Type: `string`. RouterOS `profile`.
* `protocol` - (Optional) Type: `string`. RouterOS `protocol`.
* `route_nopull` - (Optional) Type: `string`. RouterOS `route-nopull`.
* `tls_version` - (Optional) Type: `string`. RouterOS `tls-version`.
* `use_peer_dns` - (Optional) Type: `string`. RouterOS `use-peer-dns`.
* `user` - (Required) Type: `string`. RouterOS `user`.
* `verify_server_certificate` - (Optional) Type: `string`. RouterOS `verify-server-certificate`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_ovpn_client.example '*3'

# Named router
terraform import routeros_interface_ovpn_client.example 'home/*3'

# By name
terraform import routeros_interface_ovpn_client.example 'home/my-resource-name'
```
