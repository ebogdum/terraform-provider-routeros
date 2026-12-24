---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_nat_pmp"
description: |-
  Manages the RouterOS `/ip/nat-pmp` menu.
---

# Resource: routeros_ip_nat_pmp

Manages the RouterOS `/ip/nat-pmp` menu.

## Example Usage

```terraform
resource "routeros_ip_nat_pmp" "nat_pmp_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # enabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_nat_pmp.this 'home'
```
