---
subcategory: "Users & RADIUS"
page_title: "RouterOS: routeros_user"
description: |-
  Manages the RouterOS `/user` menu.
---

# Resource: routeros_user

Manages the RouterOS `/user` menu.

RouterOS never returns the password, so a password changed outside Terraform is not noticed.

## Example Usage

```terraform
resource "routeros_user" "user_example" {
  # router = "my-router"  # which router to target; omit for the default
  group = "read"
  name = "tf-example"
  password = "REDACTED"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # inactivity_policy = "replace-me"
  # inactivity_timeout = "1h"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `group` - (Required) Type: `string`. RouterOS `group`.
* `inactivity_policy` - (Optional) Type: `string`. RouterOS `inactivity-policy`.
* `inactivity_timeout` - (Optional) Type: `string`. RouterOS `inactivity-timeout`.
* `lockout_ack` - (Optional) Type: `bool`. Acknowledge that this rule may sever management traffic (required for unconditional input/forward drop/reject/tarpit rules with no match).
* `name` - (Required) Type: `string`. RouterOS `name`.
* `password` - (Optional, Sensitive) Type: `string`. Password. Kept in Terraform state; use `password_wo` to keep it out.
* `password_wo` - (Optional, Sensitive, Write-only) Type: `string`. Password that is sent to the router and never stored in plan or state. Needs Terraform 1.11 or OpenTofu 1.11.
* `password_wo_version` - (Optional) Type: `number`. Raise this number to write `password_wo` again.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `alias` - (Read-only) Type: `string`. RouterOS `alias`.
* `expired` - (Read-only) Type: `bool`. RouterOS `expired`.
* `last_logged_in` - (Read-only) Type: `string`. RouterOS `last-logged-in`.
* `type` - (Read-only) Type: `number`. RouterOS `type`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_user.example '*3'

# Named router
terraform import routeros_user.example 'home/*3'

# By name
terraform import routeros_user.example 'home/my-resource-name'
```
