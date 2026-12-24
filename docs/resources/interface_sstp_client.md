---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_sstp_client"
description: |-
  Manages the RouterOS `/interface/sstp-client` menu.
---

# Resource: routeros_interface_sstp_client

Manages the RouterOS `/interface/sstp-client` menu.

## Example Usage

```terraform
resource "routeros_interface_sstp_client" "sstp_client_example" {
  # router = "my-router"  # which router to target; omit for the default
  connect_to = "127.0.0.1"
  name = "tf-example"
  user = "myuser"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # authentication = "replace-me"
  # certificate = "replace-me"
  # default_route_distance = "replace-me"
  # dial_on_demand = "replace-me"
  # keepalive_timeout = "replace-me"
  # max_mru = "replace-me"
  # max_mtu = "replace-me"
  # mrru = "replace-me"
  # password = "REDACTED"
  # profile = "replace-me"
  # verify_server_certificate = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `add_default_route` - (Optional) Type: `string`. RouterOS `add-default-route`.
* `add_sni` - (Optional) Type: `string`. RouterOS `add-sni`.
* `authentication` - (Optional) Type: `string`. RouterOS `authentication`.
* `certificate` - (Optional) Type: `string`. RouterOS `certificate`.
* `ciphers` - (Optional) Type: `string`. RouterOS `ciphers`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `connect_to` - (Required) Type: `string`. RouterOS `connect-to`.
* `default_route_distance` - (Optional) Type: `string`. RouterOS `default-route-distance`.
* `dial_on_demand` - (Optional) Type: `string`. RouterOS `dial-on-demand`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `http_proxy` - (Optional) Type: `string`. RouterOS `http-proxy`.
* `keepalive_timeout` - (Optional) Type: `string`. RouterOS `keepalive-timeout`.
* `max_mru` - (Optional) Type: `string`. RouterOS `max-mru`.
* `max_mtu` - (Optional) Type: `string`. RouterOS `max-mtu`.
* `mrru` - (Optional) Type: `string`. RouterOS `mrru`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `pfs` - (Optional) Type: `string`. RouterOS `pfs`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `profile` - (Optional) Type: `string`. RouterOS `profile`.
* `proxy_port` - (Optional) Type: `string`. RouterOS `proxy-port`.
* `tls_version` - (Optional) Type: `string`. RouterOS `tls-version`.
* `user` - (Required) Type: `string`. RouterOS `user`.
* `verify_server_address_from_certificate` - (Optional) Type: `string`. RouterOS `verify-server-address-from-certificate`.
* `verify_server_certificate` - (Optional) Type: `string`. RouterOS `verify-server-certificate`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_sstp_client.example '*3'

# Named router
terraform import routeros_interface_sstp_client.example 'home/*3'

# By name
terraform import routeros_interface_sstp_client.example 'home/my-resource-name'
```
