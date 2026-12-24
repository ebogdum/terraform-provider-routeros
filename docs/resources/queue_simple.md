---
subcategory: "Queues"
page_title: "RouterOS: routeros_queue_simple"
description: |-
  Manages the RouterOS `/queue/simple` menu.
---

# Resource: routeros_queue_simple

Manages the RouterOS `/queue/simple` menu.

## Example Usage

```terraform
resource "routeros_queue_simple" "simple_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"
  target = "127.0.0.1/32"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # burst_limit = "replace-me"
  # burst_threshold = "replace-me"
  # burst_time = "replace-me"
  # limit_at = "replace-me"
  # max_limit = "replace-me"
  # packet_marks = "replace-me"
  # parent = "replace-me"
  # place_before = "replace-me"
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
* `dst` - (Optional) Type: `string`. RouterOS `dst`.
* `limit_at` - (Optional) Type: `string`. RouterOS `limit-at`.
* `max_limit` - (Optional) Type: `string`. RouterOS `max-limit`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `packet_marks` - (Optional) Type: `string`. RouterOS `packet-marks`.
* `parent` - (Optional) Type: `string`. RouterOS `parent`.
* `place_before` - (Optional) Type: `string`. RouterOS `.id` (e.g. `*3`) of the queue this one is moved before. The first matching queue wins, so order matters. Use `routeros_rule_order` to order several queues.
* `priority` - (Optional) Type: `string`. RouterOS `priority`.
* `queue` - (Optional) Type: `string`. RouterOS `queue`.
* `target` - (Required) Type: `string`. RouterOS `target`.
* `time` - (Optional) Type: `string`. RouterOS `time`.
* `total_bucket_size` - (Optional) Type: `string`. RouterOS `total-bucket-size`.
* `total_burst_limit` - (Optional) Type: `string`. RouterOS `total-burst-limit`.
* `total_burst_threshold` - (Optional) Type: `string`. RouterOS `total-burst-threshold`.
* `total_burst_time` - (Optional) Type: `string`. RouterOS `total-burst-time`.
* `total_limit_at` - (Optional) Type: `string`. RouterOS `total-limit-at`.
* `total_max_limit` - (Optional) Type: `string`. RouterOS `total-max-limit`.
* `total_priority` - (Optional) Type: `string`. RouterOS `total-priority`.
* `total_queue` - (Optional) Type: `string`. RouterOS `total-queue`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `place_before_ros` - (Read-only) Type: `string`. Never filled by RouterOS. **Deprecated.** RouterOS has no such property. Remove references to it.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_queue_simple.example '*3'

# Named router
terraform import routeros_queue_simple.example 'home/*3'

# By name
terraform import routeros_queue_simple.example 'home/my-resource-name'
```
