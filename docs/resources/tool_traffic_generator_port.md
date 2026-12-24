---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_traffic_generator_port"
description: |-
  Manages the RouterOS `/tool/traffic-generator/port` menu.
---

# Resource: routeros_tool_traffic_generator_port

Manages the RouterOS `/tool/traffic-generator/port` menu.

## Example Usage

```terraform
resource "routeros_tool_traffic_generator_port" "port_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # interface = "ether1"
  # name = "tf-example"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `first_header` - (Read-only) Type: `string`. RouterOS `first-header`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_tool_traffic_generator_port.example '*3'

# Named router
terraform import routeros_tool_traffic_generator_port.example 'home/*3'

# By name
terraform import routeros_tool_traffic_generator_port.example 'home/my-resource-name'
```
