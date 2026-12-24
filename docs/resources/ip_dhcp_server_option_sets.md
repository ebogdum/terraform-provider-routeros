---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_server_option_sets"
description: |-
  Manages the RouterOS `/ip/dhcp-server/option/sets` menu.
---

# Resource: routeros_ip_dhcp_server_option_sets

Manages the RouterOS `/ip/dhcp-server/option/sets` menu.

Needs existing options, see `routeros_ip_dhcp_server_option`.

## Example Usage

```terraform
resource "routeros_ip_dhcp_server_option_sets" "sets_example" {
  # router = "my-router"  # which router to target; omit for the default
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `name` - (Optional) Type: `string`. Name of the option set, referenced by `/ip/dhcp-server` `dhcp-option-set`.
* `options` - (Optional) Type: `string`. Comma-separated list of `/ip/dhcp-server/option` names in this set.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_server_option_sets.example '*3'

# Named router
terraform import routeros_ip_dhcp_server_option_sets.example 'home/*3'

# By name
terraform import routeros_ip_dhcp_server_option_sets.example 'home/my-resource-name'
```
