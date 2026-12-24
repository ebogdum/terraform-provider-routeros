---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_aaa"
description: |-
  Manages the RouterOS `/user/aaa` menu.
---

# Resource: routeros_user_aaa

Manages the RouterOS `/user/aaa` menu.

## Example Usage

```terraform
resource "routeros_user_aaa" "aaa_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # accounting = false
  # default_group = "replace-me"
  # exclude_groups = "replace-me"
  # interim_update = "1h"
  # use_radius = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `accounting` - (Optional) Type: `bool`. RouterOS `accounting`.
* `default_group` - (Optional) Type: `string`. RouterOS `default-group`.
* `exclude_groups` - (Optional) Type: `string`. RouterOS `exclude-groups`.
* `interim_update` - (Optional) Type: `string`. RouterOS `interim-update`.
* `use_radius` - (Optional) Type: `bool`. RouterOS `use-radius`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_user_aaa.this 'home'
```
