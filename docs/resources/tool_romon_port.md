---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_romon_port"
description: |-
  Manages the RouterOS `/tool/romon/port` menu.
---

# Resource: routeros_tool_romon_port

Manages the RouterOS `/tool/romon/port` menu.

## Example Usage

```terraform
resource "routeros_tool_romon_port" "port_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # cost = 100
  # forbid = false
  # interface = "ether1"
  # secrets = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `cost` - (Optional) Type: `number`. RouterOS `cost`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `forbid` - (Optional) Type: `bool`. RouterOS `forbid`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `secrets` - (Optional, Sensitive) Type: `string`. **Sensitive.**

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_tool_romon_port.example '*3'

# Named router
terraform import routeros_tool_romon_port.example 'home/*3'
```
