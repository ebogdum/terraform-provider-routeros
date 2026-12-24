---
subcategory: "System & misc"
page_title: "RouterOS: routeros_caps_man_aaa"
description: |-
  Manages the RouterOS `/caps-man/aaa` menu.
---

# Resource: routeros_caps_man_aaa

Manages the RouterOS `/caps-man/aaa` menu.

## Example Usage

```terraform
resource "routeros_caps_man_aaa" "aaa_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # called_format = "replace-me"
  # interim_update = "replace-me"
  # mac_caching = "replace-me"
  # mac_format = "replace-me"
  # mac_mode = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `called_format` - (Optional) Type: `string`. RouterOS `called-format`.
* `interim_update` - (Optional) Type: `string`. RouterOS `interim-update`.
* `mac_caching` - (Optional) Type: `string`. RouterOS `mac-caching`.
* `mac_format` - (Optional) Type: `string`. RouterOS `mac-format`.
* `mac_mode` - (Optional) Type: `string`. RouterOS `mac-mode`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_caps_man_aaa.this 'home'
```
