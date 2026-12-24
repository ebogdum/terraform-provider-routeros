---
subcategory: "System & misc"
page_title: "RouterOS: routeros_caps_man_rates"
description: |-
  Manages the RouterOS `/caps-man/rates` menu.
---

# Resource: routeros_caps_man_rates

Manages the RouterOS `/caps-man/rates` menu.

## Example Usage

```terraform
resource "routeros_caps_man_rates" "rates_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `name` - (Required) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_caps_man_rates.example '*3'

# Named router
terraform import routeros_caps_man_rates.example 'home/*3'

# By name
terraform import routeros_caps_man_rates.example 'home/my-resource-name'
```
