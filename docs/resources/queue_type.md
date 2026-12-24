---
subcategory: "Queues"
page_title: "RouterOS: routeros_queue_type"
description: |-
  Manages the RouterOS `/queue/type` menu.
---

# Resource: routeros_queue_type

Manages the RouterOS `/queue/type` menu.

## Example Usage

```terraform
resource "routeros_queue_type" "type_example" {
  # router = "my-router"  # which router to target; omit for the default
  kind = "pfifo"
  name = "tf-example"

  # Optional attributes (uncomment as needed):
  # mq_pfifo_limit = 0
  # pcq_burst_rate = 0
  # pcq_burst_threshold = 0
  # pcq_burst_time = "1h"
  # pcq_classifier = "replace-me"
  # pcq_dst_address_mask = 0
  # pcq_dst_address6_mask = 0
  # pcq_limit = 0
  # pcq_rate = 0
  # pcq_src_address_mask = 0
  # pcq_src_address6_mask = 0
  # pcq_total_limit = 0
  # pfifo_limit = 0
  # red_avg_packet = 0
  # red_burst = 0
  # red_limit = 0
  # red_max_threshold = 0
  # red_min_threshold = 0
  # sfq_allot = 0
  # sfq_perturb = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `bfifo_limit` - (Optional) Type: `string`. RouterOS `bfifo-limit`.
* `cake_ack_filter` - (Optional) Type: `string`. RouterOS `cake-ack-filter`.
* `cake_atm` - (Optional) Type: `string`. RouterOS `cake-atm`.
* `cake_autorate_ingress` - (Optional) Type: `string`. RouterOS `cake-autorate-ingress`.
* `cake_bandwidth` - (Optional) Type: `string`. RouterOS `cake-bandwidth`.
* `cake_diffserv` - (Optional) Type: `string`. RouterOS `cake-diffserv`.
* `cake_flowmode` - (Optional) Type: `string`. RouterOS `cake-flowmode`.
* `cake_memlimit` - (Optional) Type: `string`. RouterOS `cake-memlimit`.
* `cake_mpu` - (Optional) Type: `string`. RouterOS `cake-mpu`.
* `cake_nat` - (Optional) Type: `string`. RouterOS `cake-nat`.
* `cake_overhead` - (Optional) Type: `string`. RouterOS `cake-overhead`.
* `cake_overhead_scheme` - (Optional) Type: `string`. RouterOS `cake-overhead-scheme`.
* `cake_rtt` - (Optional) Type: `string`. RouterOS `cake-rtt`.
* `cake_rtt_scheme` - (Optional) Type: `string`. RouterOS `cake-rtt-scheme`.
* `cake_wash` - (Optional) Type: `string`. RouterOS `cake-wash`.
* `codel_ce_threshold` - (Optional) Type: `string`. RouterOS `codel-ce-threshold`.
* `codel_ecn` - (Optional) Type: `string`. RouterOS `codel-ecn`.
* `codel_interval` - (Optional) Type: `string`. RouterOS `codel-interval`.
* `codel_limit` - (Optional) Type: `string`. RouterOS `codel-limit`.
* `codel_target` - (Optional) Type: `string`. RouterOS `codel-target`.
* `fq_codel_ce_threshold` - (Optional) Type: `string`. RouterOS `fq-codel-ce-threshold`.
* `fq_codel_ecn` - (Optional) Type: `string`. RouterOS `fq-codel-ecn`.
* `fq_codel_flows` - (Optional) Type: `string`. RouterOS `fq-codel-flows`.
* `fq_codel_interval` - (Optional) Type: `string`. RouterOS `fq-codel-interval`.
* `fq_codel_limit` - (Optional) Type: `string`. RouterOS `fq-codel-limit`.
* `fq_codel_memlimit` - (Optional) Type: `string`. RouterOS `fq-codel-memlimit`.
* `fq_codel_quantum` - (Optional) Type: `string`. RouterOS `fq-codel-quantum`.
* `fq_codel_target` - (Optional) Type: `string`. RouterOS `fq-codel-target`.
* `kind` - (Required) Type: `string`. RouterOS `kind`.
* `mq_pfifo_limit` - (Optional) Type: `number`. RouterOS `mq-pfifo-limit`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `pcq_burst_rate` - (Optional) Type: `number`. RouterOS `pcq-burst-rate`.
* `pcq_burst_threshold` - (Optional) Type: `number`. RouterOS `pcq-burst-threshold`.
* `pcq_burst_time` - (Optional) Type: `string`. RouterOS `pcq-burst-time`.
* `pcq_classifier` - (Optional) Type: `string`. RouterOS `pcq-classifier`.
* `pcq_dst_address6_mask` - (Optional) Type: `number`. RouterOS `pcq-dst-address6-mask`.
* `pcq_dst_address_mask` - (Optional) Type: `number`. RouterOS `pcq-dst-address-mask`.
* `pcq_limit` - (Optional) Type: `number`. RouterOS `pcq-limit`.
* `pcq_rate` - (Optional) Type: `number`. RouterOS `pcq-rate`.
* `pcq_src_address6_mask` - (Optional) Type: `number`. RouterOS `pcq-src-address6-mask`.
* `pcq_src_address_mask` - (Optional) Type: `number`. RouterOS `pcq-src-address-mask`.
* `pcq_total_limit` - (Optional) Type: `number`. RouterOS `pcq-total-limit`.
* `pfifo_limit` - (Optional) Type: `number`. RouterOS `pfifo-limit`.
* `red_avg_packet` - (Optional) Type: `number`. RouterOS `red-avg-packet`.
* `red_burst` - (Optional) Type: `number`. RouterOS `red-burst`.
* `red_limit` - (Optional) Type: `number`. RouterOS `red-limit`.
* `red_max_threshold` - (Optional) Type: `number`. RouterOS `red-max-threshold`.
* `red_min_threshold` - (Optional) Type: `number`. RouterOS `red-min-threshold`.
* `sfq_allot` - (Optional) Type: `number`. RouterOS `sfq-allot`.
* `sfq_perturb` - (Optional) Type: `number`. RouterOS `sfq-perturb`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `type_name` - (Read-only) Type: `string`. RouterOS `type-name`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_queue_type.example '*3'

# Named router
terraform import routeros_queue_type.example 'home/*3'

# By name
terraform import routeros_queue_type.example 'home/my-resource-name'
```
