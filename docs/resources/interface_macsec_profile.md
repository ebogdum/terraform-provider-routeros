---
subcategory: "Interface"
page_title: "RouterOS: routeros_interface_macsec_profile"
description: |-
  Manages the RouterOS `/interface/macsec/profile` menu.
---

# Resource: routeros_interface_macsec_profile

Manages the RouterOS `/interface/macsec/profile` menu.

## Example Usage

```terraform
resource "routeros_interface_macsec_profile" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # name = "replace-me"
  # server_priority = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `ciphers` - (Optional) Type: `string`. RouterOS `ciphers`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `server_priority` - (Optional) Type: `number`. RouterOS `server-priority`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default_name` - (Read-only) Type: `string`. RouterOS `default-name`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_interface_macsec_profile.example 'home::*3'
```
