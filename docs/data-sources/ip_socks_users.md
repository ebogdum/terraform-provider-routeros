---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_socks_users"
description: |-
  Reads the RouterOS `/ip/socks/users` menu.
---

# Data Source: routeros_ip_socks_users

Reads the RouterOS `/ip/socks/users` menu.

## Example Usage

```terraform
data "routeros_ip_socks_users" "users_example" {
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

* `records` - List of matching rows. Each row is a map of strings with the property names RouterOS uses, such as `mac-address`, plus `.id`. Sensitive. **Marked sensitive**: this menu holds a secret, which RouterOS returns in the row like any other column, so an unprojected read puts it in your state file. Use `proplist` to name the columns you need.
