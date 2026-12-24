---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_mesh_port"
description: |-
  Manages the RouterOS `/interface/mesh/port` menu.
---

# Resource: routeros_interface_mesh_port

Manages the RouterOS `/interface/mesh/port` menu.

Needs an existing mesh interface.

## Example Usage

```terraform
resource "routeros_interface_mesh_port" "port_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # hello_interval = 10
  # interface = "ether1"
  # mesh = "replace-me"
  # path_cost = 10
  # port_type = "auto"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `hello_interval` - (Optional) Type: `number`. RouterOS `hello-interval`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `mesh` - (Optional) Type: `string`. RouterOS `mesh`.
* `path_cost` - (Optional) Type: `number`. RouterOS `path-cost`.
* `port_type` - (Optional) Type: `string`. RouterOS `port-type`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dr_address` - (Read-only) Type: `string`. RouterOS `dr-address`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `inactive` - (Read-only) Type: `bool`. RouterOS `inactive`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_mesh_port.example '*3'

# Named router
terraform import routeros_interface_mesh_port.example 'home/*3'
```
