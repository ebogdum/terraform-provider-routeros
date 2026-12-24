---
subcategory: "Firewall"
page_title: "RouterOS: routeros_ipv6_firewall_address_list"
description: |-
  Manages the RouterOS `/ipv6/firewall/address-list` menu.
---

# Resource: routeros_ipv6_firewall_address_list

Manages the RouterOS `/ipv6/firewall/address-list` menu.

## Example Usage

```terraform
resource "routeros_ipv6_firewall_address_list" "address_list_example" {
  # router = "my-router"  # which router to target; omit for the default
  address = "fd00:db8::/64"
  list = "my-list"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # timeout = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Required) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `list` - (Required) Type: `string`. RouterOS `list`.
* `timeout` - (Optional) Type: `string`. RouterOS `timeout`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `creation_time` - (Read-only) Type: `string`. RouterOS `creation-time`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `parent` - (Read-only) Type: `number`. RouterOS `parent`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ipv6_firewall_address_list.example '*3'

# Named router
terraform import routeros_ipv6_firewall_address_list.example 'home/*3'
```
