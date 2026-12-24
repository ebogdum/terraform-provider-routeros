---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_igmp_proxy_interface"
description: |-
  Manages the RouterOS `/routing/igmp-proxy/interface` menu.
---

# Resource: routeros_routing_igmp_proxy_interface

Manages the RouterOS `/routing/igmp-proxy/interface` menu.

## Example Usage

```terraform
resource "routeros_routing_igmp_proxy_interface" "interface_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # alternative_subnets = "replace-me"
  # interface = "ether1"
  # threshold = 1
  # upstream = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `alternative_subnets` - (Optional) Type: `string`. RouterOS `alternative-subnets`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `threshold` - (Optional) Type: `number`. RouterOS `threshold`.
* `upstream` - (Optional) Type: `bool`. RouterOS `upstream`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `inactive` - (Read-only) Type: `bool`. RouterOS `inactive`.
* `querier` - (Read-only) Type: `bool`. RouterOS `querier`.
* `rx_bytes` - (Read-only) Type: `string`. RouterOS `rx-bytes`.
* `rx_packets` - (Read-only) Type: `string`. RouterOS `rx-packets`.
* `source_ip_address` - (Read-only) Type: `string`. RouterOS `source-ip-address`.
* `tx_bytes` - (Read-only) Type: `string`. RouterOS `tx-bytes`.
* `tx_packets` - (Read-only) Type: `string`. RouterOS `tx-packets`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_igmp_proxy_interface.example '*3'

# Named router
terraform import routeros_routing_igmp_proxy_interface.example 'home/*3'
```
