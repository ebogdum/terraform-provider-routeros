---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_traffic_generator"
description: |-
  Manages the RouterOS `/tool/traffic-generator` menu.
---

# Resource: routeros_tool_traffic_generator

Manages the RouterOS `/tool/traffic-generator` menu.

## Example Usage

```terraform
resource "routeros_tool_traffic_generator" "traffic_generator_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # latency_distribution_max = "1h"
  # measure_out_of_order = false
  # stats_samples_to_keep = 0
  # test_id = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `latency_distribution_max` - (Optional) Type: `string`. RouterOS `latency-distribution-max`.
* `measure_out_of_order` - (Optional) Type: `bool`. RouterOS `measure-out-of-order`.
* `stats_samples_to_keep` - (Optional) Type: `number`. RouterOS `stats-samples-to-keep`.
* `test_id` - (Optional) Type: `number`. RouterOS `test-id`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `latency_distribution_measure_interval` - (Read-only) Type: `string`. RouterOS `latency-distribution-measure-interval`.
* `latency_distribution_samples` - (Read-only) Type: `number`. RouterOS `latency-distribution-samples`.
* `running` - (Read-only) Type: `bool`. RouterOS `running`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_tool_traffic_generator.this 'home'
```
