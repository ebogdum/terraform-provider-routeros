---
subcategory: "Scripts & scheduler"
page_title: "RouterOS: routeros_system_script"
description: |-
  Manages the RouterOS `/system/script` menu.
---

# Resource: routeros_system_script

Manages the RouterOS `/system/script` menu.

## Example Usage

```terraform
resource "routeros_system_script" "script_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"
  source = ":put \"hello\""

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # dont_require_permissions = false
  # policy = []
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `dont_require_permissions` - (Optional) Type: `bool`. RouterOS `dont-require-permissions`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `policy` - (Optional) Type: `set`. RouterOS `policy`.
* `source` - (Required) Type: `string`. RouterOS `source`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `last_time_started` - (Read-only) Type: `string`. RouterOS `last-time-started`.
* `owner` - (Read-only) Type: `string`. RouterOS `owner`.
* `run_count` - (Read-only) Type: `number`. RouterOS `run-count`.
* `run_script` - (Read-only) Type: `string`. RouterOS `run-script`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_system_script.example '*3'

# Named router
terraform import routeros_system_script.example 'home/*3'

# By name
terraform import routeros_system_script.example 'home/my-resource-name'
```
