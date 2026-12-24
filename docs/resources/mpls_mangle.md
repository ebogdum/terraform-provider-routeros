---
subcategory: "MPLS"
page_title: "RouterOS: routeros_mpls_mangle"
description: |-
  Manages the RouterOS `/mpls/mangle` menu.
---

# Resource: routeros_mpls_mangle

Manages the RouterOS `/mpls/mangle` menu.

The properties differ between RouterOS versions.

## Example Usage

```terraform
resource "routeros_mpls_mangle" "mangle_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # chain = ""
  # exp = "0"
  # set_exp = "0"
  # set_mark = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `chain` - (Optional) Type: `string`. RouterOS `chain`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `exp` - (Optional) Type: `string`. RouterOS `exp`.
* `set_exp` - (Optional) Type: `string`. RouterOS `set-exp`.
* `set_mark` - (Optional) Type: `string`. RouterOS `set-mark`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `builtin` - (Read-only) Type: `bool`. RouterOS `builtin`.
* `packets` - (Read-only) Type: `string`. RouterOS `packets`.
* `reset_counters` - (Read-only) Type: `string`. RouterOS `reset-counters`.
* `reset_counters_all` - (Read-only) Type: `string`. RouterOS `reset-counters-all`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_mpls_mangle.example '*3'

# Named router
terraform import routeros_mpls_mangle.example 'home/*3'
```
