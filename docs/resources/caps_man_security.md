---
subcategory: "System & misc"
page_title: "RouterOS: routeros_caps_man_security"
description: |-
  Manages the RouterOS `/caps-man/security` menu.
---

# Resource: routeros_caps_man_security

Manages the RouterOS `/caps-man/security` menu.

## Example Usage

```terraform
resource "routeros_caps_man_security" "security_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # encryption = "replace-me"
  # passphrase = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `encryption` - (Optional) Type: `string`. RouterOS `encryption`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `passphrase` - (Optional, Sensitive) Type: `string`. **Sensitive.**

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_caps_man_security.example '*3'

# Named router
terraform import routeros_caps_man_security.example 'home/*3'

# By name
terraform import routeros_caps_man_security.example 'home/my-resource-name'
```
