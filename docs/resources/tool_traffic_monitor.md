---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_traffic_monitor"
description: |-
  Manages the RouterOS `/tool/traffic-monitor` menu.
---

# Resource: routeros_tool_traffic_monitor

Manages the RouterOS `/tool/traffic-monitor` menu.

## Example Usage

```terraform
resource "routeros_tool_traffic_monitor" "traffic_monitor_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # on_event = "replace-me"
  # threshold = "replace-me"
  # traffic = "transmitted"
  # trigger = "v1"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `on_event` - (Optional) Type: `string`. RouterOS `on-event`.
* `threshold` - (Optional) Type: `string`. RouterOS `threshold`.
* `traffic` - (Optional) Type: `string`. RouterOS `traffic`.
* `trigger` - (Optional) Type: `string`. RouterOS `trigger`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_tool_traffic_monitor.example '*3'

# Named router
terraform import routeros_tool_traffic_monitor.example 'home/*3'

# By name
terraform import routeros_tool_traffic_monitor.example 'home/my-resource-name'
```
