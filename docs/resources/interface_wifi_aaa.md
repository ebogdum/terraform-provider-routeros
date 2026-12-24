---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_aaa"
description: |-
  Manages the RouterOS `/interface/wifi/aaa` menu.
---

# Resource: routeros_interface_wifi_aaa

Manages the RouterOS `/interface/wifi/aaa` menu.

## Example Usage

```terraform
resource "routeros_interface_wifi_aaa" "aaa_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # called_format = "replace-me"
  # calling_format = "replace-me"
  # interim_update = "replace-me"
  # mac_caching = "replace-me"
  # name = "tf-example"
  # nas_identifier = "replace-me"
  # password_format = "replace-me"
  # username_format = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `called_format` - (Optional) Type: `string`. RouterOS `called-format`.
* `calling_format` - (Optional) Type: `string`. RouterOS `calling-format`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interim_update` - (Optional) Type: `string`. RouterOS `interim-update`.
* `mac_caching` - (Optional) Type: `string`. RouterOS `mac-caching`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `nas_identifier` - (Optional) Type: `string`. RouterOS `nas-identifier`.
* `password_format` - (Optional) Type: `string`. RouterOS `password-format`.
* `username_format` - (Optional) Type: `string`. RouterOS `username-format`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wifi_aaa.example '*3'

# Named router
terraform import routeros_interface_wifi_aaa.example 'home/*3'

# By name
terraform import routeros_interface_wifi_aaa.example 'home/my-resource-name'
```
