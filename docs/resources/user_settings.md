---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user_settings"
description: |-
  Manages the RouterOS `/user/settings` menu.
---

# Resource: routeros_user_settings

Manages the RouterOS `/user/settings` menu.

## Example Usage

```terraform
resource "routeros_user_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # minimum_categories = 0
  # minimum_password_length = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `minimum_categories` - (Optional) Type: `number`. RouterOS `minimum-categories`.
* `minimum_password_length` - (Optional) Type: `number`. RouterOS `minimum-password-length`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_user_settings.this 'home'
```
