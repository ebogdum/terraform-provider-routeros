---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_list_member"
description: |-
  Manages the RouterOS `/interface/list/member` menu.
---

# Resource: routeros_interface_list_member

Manages the RouterOS `/interface/list/member` menu.

## Example Usage

```terraform
resource "routeros_interface_list_member" "member_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # interface = "ether1"
  # list = "my-list"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `list` - (Optional) Type: `string`. RouterOS `list`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `string`. RouterOS `dynamic`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_list_member.example '*3'

# Named router
terraform import routeros_interface_list_member.example 'home/*3'
```
