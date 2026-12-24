---
subcategory: "IPv6"
page_title: "RouterOS: routeros_ipv6_nd_proxy"
description: |-
  Manages the RouterOS `/ipv6/nd/proxy` menu.
---

# Resource: routeros_ipv6_nd_proxy

Manages the RouterOS `/ipv6/nd/proxy` menu.

## Example Usage

```terraform
resource "routeros_ipv6_nd_proxy" "proxy_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "10.99.0.1"
  # interface = "ether1"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ipv6_nd_proxy.example '*3'

# Named router
terraform import routeros_ipv6_nd_proxy.example 'home/*3'
```
