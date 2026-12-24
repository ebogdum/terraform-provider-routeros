---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_traffic_generator_raw_packet_template"
description: |-
  Manages the RouterOS `/tool/traffic-generator/raw-packet-template` menu.
---

# Resource: routeros_tool_traffic_generator_raw_packet_template

Manages the RouterOS `/tool/traffic-generator/raw-packet-template` menu.

## Example Usage

```terraform
resource "routeros_tool_traffic_generator_raw_packet_template" "raw_packet_template_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # data = "uninitialized"
  # data_byte = 0
  # header = "replace-me"
  # ip_header_offset = "replace-me"
  # ipv6_header_offset = "replace-me"
  # name = "tf-example"
  # port = "443"
  # random_byte_offsets_and_masks = "replace-me"
  # random_ranges = "replace-me"
  # special_footer = false
  # udp_header_offset = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `compute_checksum_from_offset` - (Optional) Type: `string`. RouterOS `compute-checksum-from-offset`.
* `data` - (Optional) Type: `string`. RouterOS `data`.
* `data_byte` - (Optional) Type: `number`. RouterOS `data-byte`.
* `header` - (Optional) Type: `string`. RouterOS `header`.
* `ip_header_offset` - (Optional) Type: `string`. RouterOS `ip-header-offset`.
* `ipv6_header_offset` - (Optional) Type: `string`. RouterOS `ipv6-header-offset`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `random_byte_offsets_and_masks` - (Optional) Type: `string`. RouterOS `random-byte-offsets-and-masks`.
* `random_ranges` - (Optional) Type: `string`. RouterOS `random-ranges`.
* `special_footer` - (Optional) Type: `bool`. RouterOS `special-footer`.
* `tcp_header_offset` - (Optional) Type: `string`. RouterOS `tcp-header-offset`.
* `udp_compute_checksum` - (Optional) Type: `string`. RouterOS `udp-compute-checksum`.
* `udp_header_offset` - (Optional) Type: `string`. RouterOS `udp-header-offset`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `header_length` - (Read-only) Type: `number`. RouterOS `header-length`.
* `random` - (Read-only) Type: `string`. RouterOS `random`.
* `specbyte` - (Read-only) Type: `string`. RouterOS `specbyte`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_tool_traffic_generator_raw_packet_template.example '*3'

# Named router
terraform import routeros_tool_traffic_generator_raw_packet_template.example 'home/*3'

# By name
terraform import routeros_tool_traffic_generator_raw_packet_template.example 'home/my-resource-name'
```
