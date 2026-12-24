---
subcategory: "IP"
page_title: "RouterOS: routeros_ip_vrf"
description: |-
  Manages the RouterOS `/ip/vrf` menu.
---

# Resource: routeros_ip_vrf

Manages the RouterOS `/ip/vrf` menu.

## Example Usage

```terraform
resource "routeros_ip_vrf" "vrf_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # interfaces = "replace-me"
  # name = "tf-example"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interfaces` - (Optional) Type: `string`. RouterOS `interfaces`.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `builtin` - (Read-only) Type: `bool`. RouterOS `builtin`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_vrf.example '*3'

# Named router
terraform import routeros_ip_vrf.example 'home/*3'

# By name
terraform import routeros_ip_vrf.example 'home/my-resource-name'
```
