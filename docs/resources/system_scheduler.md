---
subcategory: "Scripts & scheduler"
page_title: "RouterOS: routeros_system_scheduler"
description: |-
  Manages the RouterOS `/system/scheduler` menu.
---

# Resource: routeros_system_scheduler

Manages the RouterOS `/system/scheduler` menu.

## Example Usage

```terraform
resource "routeros_system_scheduler" "scheduler_example" {
  # router = "my-router"  # which router to target; omit for the default
  name     = "tf-example"
  on_event = ":put \"tick\""

  comment  = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # interval = "1h"
  # policy = "replace-me"
  # start_date = "replace-me"
  # start_time = "23:57:05"  # or "startup" to run once at boot
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interval` - (Optional) Type: `string`. RouterOS `interval`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `on_event` - (Optional) Type: `string`. RouterOS `on-event`.
* `policy` - (Optional) Type: `string`. RouterOS `policy`.
* `start_date` - (Optional) Type: `string`. RouterOS `start-date`.
* `start_time` - (Optional) Type: `string`. A specific HH:MM:SS time, or the keyword `startup` to run once when RouterOS boots.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `next_run` - (Read-only) Type: `string`. RouterOS `next-run`.
* `owner` - (Read-only) Type: `string`. RouterOS `owner`.
* `run_count` - (Read-only) Type: `number`. RouterOS `run-count`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_system_scheduler.example '*3'

# Named router
terraform import routeros_system_scheduler.example 'home/*3'

# By name
terraform import routeros_system_scheduler.example 'home/my-resource-name'
```
