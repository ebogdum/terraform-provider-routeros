---
subcategory: "System"
page_title: "RouterOS: routeros_system_console"
description: |-
  Manages the RouterOS `/system/console` menu.
---

# Resource: routeros_system_console

Manages the RouterOS `/system/console` menu.

Read-only: rows are the console sessions that are open now.

## Example Usage

```terraform
resource "routeros_system_console" "console_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # channel = 0
  # port = "443"
  # term = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `channel` - (Optional) Type: `number`. RouterOS `channel`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `term` - (Optional) Type: `string`. RouterOS `term`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `free` - (Read-only) Type: `bool`. RouterOS `free`.
* `used` - (Read-only) Type: `bool`. RouterOS `used`.
* `vc` - (Read-only) Type: `number`. RouterOS `vc`.
* `vcno` - (Read-only) Type: `number`. RouterOS `vcno`.
* `wedged` - (Read-only) Type: `bool`. RouterOS `wedged`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_system_console.example '*3'

# Named router
terraform import routeros_system_console.example 'home/*3'
```
