---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_ipsec_policy_group"
description: |-
  Manages the RouterOS `/ip/ipsec/policy/group` menu.
---

# Resource: routeros_ip_ipsec_policy_group

Manages the RouterOS `/ip/ipsec/policy/group` menu.

## Example Usage

```terraform
resource "routeros_ip_ipsec_policy_group" "this" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # name = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
terraform import routeros_ip_ipsec_policy_group.example 'home::*3'
```
