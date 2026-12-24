---
subcategory: "System"
page_title: "RouterOS: routeros_system_package_local_update_mirror"
description: |-
  Manages the RouterOS `/system/package/local-update/mirror` menu.
---

# Resource: routeros_system_package_local_update_mirror

Manages the RouterOS `/system/package/local-update/mirror` menu.

## Example Usage

```terraform
resource "routeros_system_package_local_update_mirror" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # check_interval = "replace-me"
  # enabled = true
  # primary_server = "replace-me"
  # secondary_server = "replace-me"
  # user = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `check_interval` - (Optional) Type: `string`. RouterOS `check-interval`.
* `enabled` - (Optional) Type: `bool`. RouterOS `enabled`.
* `primary_server` - (Optional) Type: `string`. RouterOS `primary-server`.
* `secondary_server` - (Optional) Type: `string`. RouterOS `secondary-server`.
* `user` - (Optional) Type: `string`. RouterOS `user`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_package_local_update_mirror.this 'home'
```
