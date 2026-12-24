---
subcategory: "Queues"
page_title: "RouterOS: routeros_queue_tree"
description: |-
  Manages the RouterOS `/queue/tree` menu.
---

# Resource: routeros_queue_tree

Manages the RouterOS `/queue/tree` menu.

## Example Usage

```terraform
resource "routeros_queue_tree" "tree_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"
  parent = "global"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # burst_limit = "replace-me"
  # burst_threshold = "replace-me"
  # burst_time = "replace-me"
  # limit_at = "replace-me"
  # max_limit = "replace-me"
  # packet_mark = "replace-me"
  # priority = "replace-me"
  # queue = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `bucket_size` - (Optional) Type: `string`. RouterOS `bucket-size`.
* `burst_limit` - (Optional) Type: `string`. RouterOS `burst-limit`.
* `burst_threshold` - (Optional) Type: `string`. RouterOS `burst-threshold`.
* `burst_time` - (Optional) Type: `string`. RouterOS `burst-time`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `limit_at` - (Optional) Type: `string`. RouterOS `limit-at`.
* `max_limit` - (Optional) Type: `string`. RouterOS `max-limit`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `packet_mark` - (Optional) Type: `string`. RouterOS `packet-mark`.
* `parent` - (Required) Type: `string`. Parent queue ("global" for top-level, or another queue's name/id).
* `priority` - (Optional) Type: `string`. RouterOS `priority`.
* `queue` - (Optional) Type: `string`. RouterOS `queue`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `place_before` - (Read-only) Type: `string`. Always null: RouterOS does not order the queue tree. **Deprecated.** RouterOS does not order the queue tree. Remove references to it.
* `place_before_ros` - (Read-only) Type: `string`. Never filled by RouterOS. **Deprecated.** RouterOS has no such property. Remove references to it.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_queue_tree.example '*3'

# Named router
terraform import routeros_queue_tree.example 'home/*3'

# By name
terraform import routeros_queue_tree.example 'home/my-resource-name'
```
