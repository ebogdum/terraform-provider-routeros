---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_packing"
description: |-
  Manages the RouterOS `/ip/packing` menu.
---

# Resource: routeros_ip_packing

Manages the RouterOS `/ip/packing` menu.

## Example Usage

```terraform
resource "routeros_ip_packing" "packing_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"

  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `aggregated_size` - (Optional) Type: `string`. RouterOS `aggregated-size`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `packing` - (Optional) Type: `string`. RouterOS `packing`.
* `unpacking` - (Optional) Type: `string`. RouterOS `unpacking`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_packing.example '*3'

# Named router
terraform import routeros_ip_packing.example 'home/*3'
```
