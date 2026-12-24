---
subcategory: "PPP"
page_title: "RouterOS: routeros_ppp_l2tp_secret"
description: |-
  Manages the RouterOS `/ppp/l2tp-secret` menu.
---

# Resource: routeros_ppp_l2tp_secret

Manages the RouterOS `/ppp/l2tp-secret` menu.

The properties differ between RouterOS versions.

## Example Usage

```terraform
resource "routeros_ppp_l2tp_secret" "l2tp_secret_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # secret = "REDACTED"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `secret` - (Optional, Sensitive) Type: `string`. **Sensitive.**

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ppp_l2tp_secret.example '*3'

# Named router
terraform import routeros_ppp_l2tp_secret.example 'home/*3'
```
