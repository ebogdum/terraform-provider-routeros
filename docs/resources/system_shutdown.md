---
subcategory: "System"
page_title: "RouterOS: routeros_system_shutdown"
description: |-
  Runs the RouterOS `/system/shutdown` command. Change `trigger` to run it again.
---

# Resource: routeros_system_shutdown

Runs the RouterOS `/system/shutdown` command. Change `trigger` to run it again.

Powers the router off. Someone has to switch it on again by hand.

## Example Usage

```terraform
resource "routeros_system_shutdown" "shutdown_example" {
  # router = "my-router"  # which router to target; omit for the default
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `params` - (Optional, Sensitive) Type: `map`. Parameters of the command, sent to RouterOS as they are. Keys with dots are allowed. Example: { ca = "my-ca", name = "new-cert" }.
* `target_id` - (Optional) Type: `string`. RouterOS `.id` of the row the command works on. Commands that work on one row need it.
* `trigger` - (Optional) Type: `string`. Change it to run the command again.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `output` - (Read-only, Sensitive) Type: `list`. Rows the command returned.
* `id` - (Read-only) Type: `string`. Random identifier of this run.
