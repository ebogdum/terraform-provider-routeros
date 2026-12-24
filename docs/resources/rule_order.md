---
subcategory: "Firewall"
page_title: "RouterOS: routeros_rule_order"
description: |-
  Keeps the rules of an ordered menu in a given order.
---

# Resource: routeros_rule_order

Keeps the listed rules of an ordered menu, such as a firewall chain, in the given order. Rules that are not listed are left alone. Destroying it changes nothing on the router. Do not also set `position` or `place_before` on the listed rules.

## Example Usage

```terraform
resource "routeros_ip_firewall_filter" "established" {
  chain            = "input"
  action           = "accept"
  connection_state = "established,related"
}

resource "routeros_ip_firewall_filter" "ssh" {
  chain    = "input"
  action   = "accept"
  protocol = "tcp"
  dst_port = "22"
}

resource "routeros_ip_firewall_filter" "drop_wan" {
  chain        = "input"
  action       = "drop"
  in_interface = "ether1"
}

resource "routeros_rule_order" "input" {
  menu = "/ip/firewall/filter"
  sequence = [
    routeros_ip_firewall_filter.established.id,
    routeros_ip_firewall_filter.ssh.id,
    routeros_ip_firewall_filter.drop_wan.id,
  ]
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `menu` - (Required) Type: `string`. Menu that holds the rules, such as `/ip/firewall/filter`.
* `sequence` - (Required) Type: `list`. Ids of the rules, first to last.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Identifier of this ordering.

## Import

Import by menu path, optionally prefixed by the router name. The current order becomes the state:

```sh
terraform import routeros_rule_order.example /ip/firewall/filter
terraform import routeros_rule_order.example home::/ip/firewall/filter
```
