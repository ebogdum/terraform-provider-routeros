---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_macsec"
description: |-
  Manages the RouterOS `/interface/macsec` menu.
---

# Resource: routeros_interface_macsec

Manages the RouterOS `/interface/macsec` menu.

Needs an existing base interface.

## Example Usage

```terraform
resource "routeros_interface_macsec" "macsec_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # mtu = "replace-me"
  # name = "tf-example"
  # profile = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `cak` - (Optional) Type: `string`. RouterOS `cak`.
* `ckn` - (Optional) Type: `string`. RouterOS `ckn`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `mtu` - (Optional) Type: `string`. RouterOS `mtu`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `profile` - (Optional) Type: `string`. RouterOS `profile`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_macsec.example '*3'

# Named router
terraform import routeros_interface_macsec.example 'home/*3'

# By name
terraform import routeros_interface_macsec.example 'home/my-resource-name'
```
