---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_registration_table"
description: |-
  Manages the RouterOS `/interface/wifi/registration-table` menu.
---

# Resource: routeros_interface_wifi_registration_table

Manages the RouterOS `/interface/wifi/registration-table` menu.

Read-only: rows are the clients that are connected now, so they can only be imported.

## Example Usage

```terraform
resource "routeros_interface_wifi_registration_table" "registration_table_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wifi_registration_table.example '*3'

# Named router
terraform import routeros_interface_wifi_registration_table.example 'home/*3'
```
