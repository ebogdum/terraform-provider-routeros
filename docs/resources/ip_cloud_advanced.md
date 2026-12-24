---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_cloud_advanced"
description: |-
  Manages the RouterOS `/ip/cloud/advanced` menu.
---

# Resource: routeros_ip_cloud_advanced

Manages the RouterOS `/ip/cloud/advanced` menu.

## Example Usage

```terraform
resource "routeros_ip_cloud_advanced" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # use_local_address = true
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `use_local_address` - (Optional) Type: `bool`. RouterOS `use-local-address`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_ip_cloud_advanced.this 'home'
```
