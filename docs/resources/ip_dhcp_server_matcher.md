---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_server_matcher"
description: |-
  Manages the RouterOS `/ip/dhcp-server/matcher` menu.
---

# Resource: routeros_ip_dhcp_server_matcher

Manages the RouterOS `/ip/dhcp-server/matcher` menu.

The values accepted for the matching type differ between RouterOS versions.

## Example Usage

```terraform
resource "routeros_ip_dhcp_server_matcher" "matcher_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address_pool` - (Optional) Type: `string`. RouterOS `address-pool`.
* `code` - (Optional) Type: `string`. RouterOS `code`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `matching_type` - (Optional) Type: `string`. RouterOS `matching-type`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `option_set` - (Optional) Type: `string`. RouterOS `option-set`.
* `server` - (Optional) Type: `string`. RouterOS `server`.
* `value` - (Optional) Type: `string`. RouterOS `value`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_server_matcher.example '*3'

# Named router
terraform import routeros_ip_dhcp_server_matcher.example 'home/*3'

# By name
terraform import routeros_ip_dhcp_server_matcher.example 'home/my-resource-name'
```
