---
subcategory: "Storage"
page_title: "RouterOS: routeros_partition"
description: |-
  Manages the RouterOS `/partition` menu.
---

# Resource: routeros_partition

Manages the RouterOS `/partition` menu.

## Example Usage

```terraform
resource "routeros_partition" "partition_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # fallback_to = "replace-me"
  # name = "tf-example"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `fallback_to` - (Optional) Type: `string`. RouterOS `fallback-to`.
* `name` - (Optional) Type: `string`. RouterOS `name`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `activate` - (Read-only) Type: `string`. RouterOS `activate`.
* `active` - (Read-only) Type: `bool`. RouterOS `active`.
* `running` - (Read-only) Type: `bool`. RouterOS `running`.
* `size` - (Read-only) Type: `number`. RouterOS `size`.
* `version` - (Read-only) Type: `string`. RouterOS `version`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_partition.example '*3'

# Named router
terraform import routeros_partition.example 'home/*3'

# By name
terraform import routeros_partition.example 'home/my-resource-name'
```
