---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_pppoe_server"
description: |-
  Manages the RouterOS `/interface/pppoe-server` menu.
---

# Resource: routeros_interface_pppoe_server

Manages the RouterOS `/interface/pppoe-server` menu.

Needs an interface to listen on.

## Example Usage

```terraform
resource "routeros_interface_pppoe_server" "pppoe_server_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # name = "tf-example"
  # service = "replace-me"
  # user = "myuser"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `service` - (Optional) Type: `string`. RouterOS `service`.
* `user` - (Optional) Type: `string`. RouterOS `user`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_pppoe_server.example '*3'

# Named router
terraform import routeros_interface_pppoe_server.example 'home/*3'

# By name
terraform import routeros_interface_pppoe_server.example 'home/my-resource-name'
```
