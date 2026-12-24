---
subcategory: "IPv6"
page_title: "RouterOS: routeros_ipv6_route"
description: |-
  Manages the RouterOS `/ipv6/route` menu.
---

# Resource: routeros_ipv6_route

Manages the RouterOS `/ipv6/route` menu.

## Example Usage

```terraform
resource "routeros_ipv6_route" "route_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # distance = 0
  # dst_address = "10.99.0.0/24"
  # gateway = "replace-me"
  # routing_table = "main"
  # scope = 0
  # target_scope = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `blackhole` - (Optional) Type: `string`. RouterOS `blackhole`.
* `check_gateway` - (Optional) Type: `string`. RouterOS `check-gateway`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `distance` - (Optional) Type: `number`. RouterOS `distance`.
* `dst_address` - (Optional) Type: `string`. RouterOS `dst-address`.
* `gateway` - (Optional) Type: `string`. RouterOS `gateway`.
* `pref_src` - (Optional) Type: `string`. RouterOS `pref-src`.
* `routing_table` - (Optional) Type: `string`. RouterOS `routing-table`.
* `scope` - (Optional) Type: `number`. RouterOS `scope`.
* `target_scope` - (Optional) Type: `number`. RouterOS `target-scope`.
* `vrf_interface` - (Optional) Type: `string`. RouterOS `vrf-interface`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `active` - (Read-only) Type: `bool`. RouterOS `active`.
* `connect` - (Read-only) Type: `bool`. RouterOS `connect`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `immediate_gw` - (Read-only) Type: `string`. RouterOS `immediate-gw`.
* `inactive` - (Read-only) Type: `bool`. RouterOS `inactive`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ipv6_route.example '*3'

# Named router
terraform import routeros_ipv6_route.example 'home/*3'
```
