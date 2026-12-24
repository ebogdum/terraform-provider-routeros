---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_sstp_server"
description: |-
  Manages the RouterOS `/interface/sstp-server` menu.
---

# Resource: routeros_interface_sstp_server

Manages the RouterOS `/interface/sstp-server` menu.

## Example Usage

```terraform
resource "routeros_interface_sstp_server" "sstp_server_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"
  user = "myuser"

  comment = "managed by terraform"
  disabled = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `user` - (Required) Type: `string`. RouterOS `user`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_sstp_server.example '*3'

# Named router
terraform import routeros_interface_sstp_server.example 'home/*3'

# By name
terraform import routeros_interface_sstp_server.example 'home/my-resource-name'
```
