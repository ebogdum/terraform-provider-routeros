---
subcategory: "System"
page_title: "RouterOS: routeros_system_logging"
description: |-
  Manages the RouterOS `/system/logging` menu.
---

# Resource: routeros_system_logging

Manages the RouterOS `/system/logging` menu.

## Example Usage

```terraform
resource "routeros_system_logging" "logging_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # action = "replace-me"
  # prefix = "replace-me"
  # regex = "replace-me"
  # topics = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Optional) Type: `string`. RouterOS `action`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `prefix` - (Optional) Type: `string`. RouterOS `prefix`.
* `regex` - (Optional) Type: `string`. RouterOS `regex`.
* `topics` - (Optional) Type: `string`. RouterOS `topics`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `name` - (Read-only) Type: `string`. RouterOS `name`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_system_logging.example '*3'

# Named router
terraform import routeros_system_logging.example 'home/*3'

# By name
terraform import routeros_system_logging.example 'home/my-resource-name'
```
