---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_upnp_interfaces"
description: |-
  Manages the RouterOS `/ip/upnp/interfaces` menu.
---

# Resource: routeros_ip_upnp_interfaces

Manages the RouterOS `/ip/upnp/interfaces` menu.

## Example Usage

```terraform
resource "routeros_ip_upnp_interfaces" "interfaces_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"
  type = "internal"

  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `forced_ip` - (Optional) Type: `string`. RouterOS `forced-ip`.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `type` - (Required) Type: `string`. RouterOS `type`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_upnp_interfaces.example '*3'

# Named router
terraform import routeros_ip_upnp_interfaces.example 'home/*3'
```
