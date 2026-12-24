---
subcategory: "OSPF"
page_title: "RouterOS: routeros_routing_ospf_interface_template"
description: |-
  Reads the RouterOS `/routing/ospf/interface-template` menu.
---

# Data Source: routeros_routing_ospf_interface_template

Reads the RouterOS `/routing/ospf/interface-template` menu.

## Example Usage

```terraform
data "routeros_routing_ospf_interface_template" "interface_template_example" {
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
