---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_security_multi_passphrase"
description: |-
  Reads the RouterOS `/interface/wifi/security/multi-passphrase` menu.
---

# Data Source: routeros_interface_wifi_security_multi_passphrase

Reads the RouterOS `/interface/wifi/security/multi-passphrase` menu.

## Example Usage

```terraform
data "routeros_interface_wifi_security_multi_passphrase" "multi_passphrase_example" {
  # router = "my-router"  # omit for the default router
  # filter = { group = "guest-group" }

  # Omit proplist and every PSK lands in state in cleartext.
  proplist = [".id", "group", "vlan-id"]
}
```

## Argument Reference

This data source supports the following arguments:

* `router` - (Optional) Name of the router, as in the `routers` map. Omit to use the default router.
* `filter` - (Optional) Property names and values. Only rows that match all of them are returned.
* `proplist` - (Optional) List of properties to return. Omit to return all of them, `passphrase` included.

## Attribute Reference

This data source exports the following attributes in addition to the arguments above:

* `records` - List of matching rows as string maps, plus the device's `.id`. Marked sensitive: RouterOS returns
  `passphrase` in cleartext to an account holding the `sensitive` policy, so an unprojected read puts every PSK in
  your state file. Use `proplist` to leave it out:

```terraform
data "routeros_interface_wifi_security_multi_passphrase" "groups" {
  proplist = [".id", "group", "vlan-id"]
}
```
