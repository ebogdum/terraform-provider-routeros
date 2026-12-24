---
subcategory: "WireGuard"
page_title: "RouterOS: routeros_interface_wireguard_peers"
description: |-
  Manages the RouterOS `/interface/wireguard/peers` menu.
---

# Resource: routeros_interface_wireguard_peers

Manages the RouterOS `/interface/wireguard/peers` menu.

Set `interface` to the name of an existing WireGuard interface.

## Example Usage

```terraform
resource "routeros_interface_wireguard_peers" "peers_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # allowed_address = "10.99.0.0/24"
  # client_address = "10.99.0.0/24"
  # client_allowed_address = "10.99.0.0/24"
  # client_dns = "replace-me"
  # client_endpoint = "replace-me"
  # client_keepalive = "1h"
  # client_listen_port = "443"
  # endpoint_address = "10.99.0.0/24"
  # endpoint_port = "443"
  # interface = "ether1"
  # name = "tf-example"
  # persistent_keepalive = "1h"
  # preshared_key = "REDACTED"
  # private_key = "REDACTED"
  # public_key = "REDACTED"
  # responder = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allowed_address` - (Optional) Type: `string`. RouterOS `allowed-address`.
* `client_address` - (Optional) Type: `string`. RouterOS `client-address`.
* `client_allowed_address` - (Optional) Type: `string`. RouterOS `client-allowed-address`.
* `client_dns` - (Optional) Type: `string`. RouterOS `client-dns`.
* `client_endpoint` - (Optional) Type: `string`. RouterOS `client-endpoint`.
* `client_keepalive` - (Optional) Type: `string`. RouterOS `client-keepalive`.
* `client_listen_port` - (Optional) Type: `number`. RouterOS `client-listen-port`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `endpoint_address` - (Optional) Type: `string`. RouterOS `endpoint-address`.
* `endpoint_port` - (Optional) Type: `number`. RouterOS `endpoint-port`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `persistent_keepalive` - (Optional) Type: `string`. RouterOS `persistent-keepalive`.
* `preshared_key` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `private_key` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `public_key` - (Optional) Type: `string`. RouterOS `public-key`.
* `responder` - (Optional) Type: `bool`. RouterOS `responder`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `client_config` - (Read-only) Type: `string`. RouterOS `client-config`.
* `client_qr` - (Read-only) Type: `string`. RouterOS `client-qr`.
* `current_endpoint_address` - (Read-only) Type: `string`. RouterOS `current-endpoint-address`.
* `current_endpoint_port` - (Read-only) Type: `number`. RouterOS `current-endpoint-port`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `endpoint` - (Read-only) Type: `string`. RouterOS `endpoint`.
* `last_handshake` - (Read-only) Type: `string`. RouterOS `last-handshake`.
* `rx` - (Read-only) Type: `string`. RouterOS `rx`.
* `tx` - (Read-only) Type: `string`. RouterOS `tx`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wireguard_peers.example '*3'

# Named router
terraform import routeros_interface_wireguard_peers.example 'home/*3'

# By name
terraform import routeros_interface_wireguard_peers.example 'home/my-resource-name'
```
