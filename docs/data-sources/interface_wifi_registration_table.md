---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_registration_table"
description: |-
  Reads the RouterOS `/interface/wifi/registration-table` menu.
---

# Data Source: routeros_interface_wifi_registration_table

Reads the RouterOS `/interface/wifi/registration-table` menu.

## Example Usage

```terraform
data "routeros_interface_wifi_registration_table" "registration_table_example" {
  # router   = "my-router"  # omit for the default router
  # filter   = { name = "some-name" }
  # proplist = ["name", "address"]
}
```

## Argument Reference

This data source supports the following arguments:

* `router` - (Optional) Name of the router, as in the `routers` map. Omit to use the default router.
* `filter` - (Optional) Property names and values. Only rows that match all of them are returned.
* `proplist` - (Optional) List of properties to return. Omit to return all of them.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `records` - List of matching rows. Each row is a map of strings with the property names RouterOS uses, such as `mac-address`, plus `.id`.
