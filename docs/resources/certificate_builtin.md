---
subcategory: "Certificates"
page_title: "RouterOS: routeros_certificate_builtin"
description: |-
  Manages the RouterOS `/certificate/builtin` menu.
---

# Resource: routeros_certificate_builtin

Manages the RouterOS `/certificate/builtin` menu.

Read-only: RouterOS creates these certificates itself, so they can only be imported.

## Example Usage

```terraform
resource "routeros_certificate_builtin" "builtin_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # akid = "replace-me"
  # common_name = "replace-me"
  # country = "replace-me"
  # days_valid = 0
  # invalid_after = "replace-me"
  # invalid_before = "replace-me"
  # issuer = "replace-me"
  # key_type = "replace-me"
  # key_usage = []
  # locality = "replace-me"
  # organization = "replace-me"
  # serial_number = "replace-me"
  # skid = "replace-me"
  # state = "replace-me"
  # subject_alt_name = "replace-me"
  # unit = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `akid` - (Optional) Type: `string`. RouterOS `akid`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `common_name` - (Optional) Type: `string`. RouterOS `common-name`.
* `country` - (Optional) Type: `string`. RouterOS `country`.
* `days_valid` - (Optional) Type: `number`. RouterOS `days-valid`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `invalid_after` - (Optional) Type: `string`. RouterOS `invalid-after`.
* `invalid_before` - (Optional) Type: `string`. RouterOS `invalid-before`.
* `issuer` - (Optional) Type: `string`. RouterOS `issuer`.
* `key_size` - (Optional) Type: `string`. RouterOS `key-size`.
* `key_type` - (Optional) Type: `string`. RouterOS `key-type`.
* `key_usage` - (Optional) Type: `set`. RouterOS `key-usage`.
* `locality` - (Optional) Type: `string`. RouterOS `locality`.
* `organization` - (Optional) Type: `string`. RouterOS `organization`.
* `serial_number` - (Optional) Type: `string`. RouterOS `serial-number`.
* `skid` - (Optional) Type: `string`. RouterOS `skid`.
* `state` - (Optional) Type: `string`. RouterOS `state`.
* `subject_alt_name` - (Optional) Type: `string`. RouterOS `subject-alt-name`.
* `unit` - (Optional) Type: `string`. RouterOS `unit`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_certificate_builtin.example '*3'

# Named router
terraform import routeros_certificate_builtin.example 'home/*3'
```
