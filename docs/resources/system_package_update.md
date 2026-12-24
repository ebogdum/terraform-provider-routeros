---
subcategory: "System"
page_title: "RouterOS: routeros_system_package_update"
description: |-
  Manages the RouterOS `/system/package/update` menu.
---

# Resource: routeros_system_package_update

Manages the RouterOS `/system/package/update` menu.

## Example Usage

```terraform
resource "routeros_system_package_update" "update_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # channel = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `channel` - (Optional) Type: `string`. RouterOS `channel`.
* `check_certificate` - (Optional) Type: `string`. RouterOS `check-certificate`.
* `ip_version` - (Optional) Type: `string`. RouterOS `ip-version`.
* `mode` - (Optional) Type: `string`. RouterOS `mode`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `installed_version` - (Read-only) Type: `string`. RouterOS `installed-version`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_package_update.this 'home'
```
