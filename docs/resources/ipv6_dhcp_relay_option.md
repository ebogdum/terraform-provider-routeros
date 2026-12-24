---
subcategory: "IPv6"
page_title: "RouterOS: routeros_ipv6_dhcp_relay_option"
description: |-
  Manages the RouterOS `/ipv6/dhcp-relay/option` menu.
---

# Resource: routeros_ipv6_dhcp_relay_option

Manages the RouterOS `/ipv6/dhcp-relay/option` menu.

## Example Usage

```terraform
resource "routeros_ipv6_dhcp_relay_option" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # code = 0
  # name = "replace-me"
  # only_if_mac_available = true
  # value = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `code` - (Optional) Type: `number`. RouterOS `code`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `only_if_mac_available` - (Optional) Type: `bool`. RouterOS `only-if-mac-available`.
* `value` - (Optional) Type: `string`. RouterOS `value`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_ipv6_dhcp_relay_option.example 'home::*3'
```
