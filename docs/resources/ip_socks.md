---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_socks"
description: |-
  Manages the RouterOS `/ip/socks` menu.
---

# Resource: routeros_ip_socks

Manages the RouterOS `/ip/socks` menu.

## Example Usage

```terraform
resource "routeros_ip_socks" "socks_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # auth_method = "replace-me"
  # connection_idle_timeout = "1h"
  # enabled = false
  # max_connections = 0
  # port = "443"
  # version = 0
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `auth_method` - (Optional) Type: `string`. RouterOS `auth-method`.
* `connection_idle_timeout` - (Optional) Type: `string`. RouterOS `connection-idle-timeout`.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `max_connections` - (Optional) Type: `number`. RouterOS `max-connections`.
* `port` - (Optional) Type: `number`. RouterOS `port`.
* `version` - (Optional) Type: `number`. RouterOS `version`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_socks.this 'home'
```
