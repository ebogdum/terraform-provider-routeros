---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_reverse_proxy"
description: |-
  Manages the RouterOS `/ip/reverse-proxy` menu.
---

# Resource: routeros_ip_reverse_proxy

Manages the RouterOS `/ip/reverse-proxy` menu.

The properties differ between RouterOS versions.

## Example Usage

```terraform
resource "routeros_ip_reverse_proxy" "reverse_proxy_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `certificate` - (Optional) Type: `string`. RouterOS `certificate`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `ip_address` - (Optional) Type: `string`. RouterOS `ip-address`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `sni` - (Optional) Type: `string`. RouterOS `sni`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_reverse_proxy.example '*3'

# Named router
terraform import routeros_ip_reverse_proxy.example 'home/*3'
```
