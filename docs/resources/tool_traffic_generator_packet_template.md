---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_traffic_generator_packet_template"
description: |-
  Manages the RouterOS `/tool/traffic-generator/packet-template` menu.
---

# Resource: routeros_tool_traffic_generator_packet_template

Manages the RouterOS `/tool/traffic-generator/packet-template` menu.

## Example Usage

```terraform
resource "routeros_tool_traffic_generator_packet_template" "packet_template_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # data = "uninitialized"
  # data_byte = 0
  # header_stack = "replace-me"
  # interface = "ether1"
  # ip_id = "replace-me"
  # name = "tf-example"
  # port = "443"
  # tcp_ack = "replace-me"
  # tcp_data_offset = "replace-me"
  # tcp_dst_port = "443"
  # tcp_flags = "replace-me"
  # tcp_src_port = "443"
  # tcp_syn = "replace-me"
  # tcp_urgent_pointer = "replace-me"
  # tcp_window_size = "replace-me"
  # vlan_id = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `compute_checksum_from_offset` - (Optional) Type: `string`. RouterOS `compute-checksum-from-offset`.
* `data` - (Optional) Type: `string`. RouterOS `data`.
* `data_byte` - (Optional) Type: `number`. RouterOS `data-byte`.
* `header_stack` - (Optional) Type: `string`. RouterOS `header-stack`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `ip_dscp` - (Optional) Type: `string`. RouterOS `ip-dscp`.
* `ip_dst` - (Optional) Type: `string`. RouterOS `ip-dst`.
* `ip_frag_off` - (Optional) Type: `string`. RouterOS `ip-frag-off`.
* `ip_gateway` - (Optional) Type: `string`. RouterOS `ip-gateway`.
* `ip_id` - (Optional) Type: `string`. RouterOS `ip-id`.
* `ip_protocol` - (Optional) Type: `string`. RouterOS `ip-protocol`.
* `ip_src` - (Optional) Type: `string`. RouterOS `ip-src`.
* `ip_ttl` - (Optional) Type: `string`. RouterOS `ip-ttl`.
* `ipv6_dst` - (Optional) Type: `string`. RouterOS `ipv6-dst`.
* `ipv6_flow_label` - (Optional) Type: `string`. RouterOS `ipv6-flow-label`.
* `ipv6_gateway` - (Optional) Type: `string`. RouterOS `ipv6-gateway`.
* `ipv6_hop_limit` - (Optional) Type: `string`. RouterOS `ipv6-hop-limit`.
* `ipv6_next_header` - (Optional) Type: `string`. RouterOS `ipv6-next-header`.
* `ipv6_src` - (Optional) Type: `string`. RouterOS `ipv6-src`.
* `ipv6_traffic_class` - (Optional) Type: `string`. RouterOS `ipv6-traffic-class`.
* `mac_dst` - (Optional) Type: `string`. RouterOS `mac-dst`.
* `mac_protocol` - (Optional) Type: `string`. RouterOS `mac-protocol`.
* `mac_src` - (Optional) Type: `string`. RouterOS `mac-src`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `random_byte_offsets_and_masks` - (Optional) Type: `string`. RouterOS `random-byte-offsets-and-masks`.
* `random_ranges` - (Optional) Type: `string`. RouterOS `random-ranges`.
* `raw_header` - (Optional) Type: `string`. RouterOS `raw-header`.
* `special_footer` - (Optional) Type: `string`. RouterOS `special-footer`.
* `tcp_ack` - (Optional) Type: `string`. RouterOS `tcp-ack`.
* `tcp_data_offset` - (Optional) Type: `string`. RouterOS `tcp-data-offset`.
* `tcp_dst_port` - (Optional) Type: `string`. RouterOS `tcp-dst-port`.
* `tcp_flags` - (Optional) Type: `string`. RouterOS `tcp-flags`.
* `tcp_src_port` - (Optional) Type: `string`. RouterOS `tcp-src-port`.
* `tcp_syn` - (Optional) Type: `string`. RouterOS `tcp-syn`.
* `tcp_urgent_pointer` - (Optional) Type: `string`. RouterOS `tcp-urgent-pointer`.
* `tcp_window_size` - (Optional) Type: `string`. RouterOS `tcp-window-size`.
* `udp_checksum` - (Optional) Type: `string`. RouterOS `udp-checksum`.
* `udp_dst_port` - (Optional) Type: `string`. RouterOS `udp-dst-port`.
* `udp_src_port` - (Optional) Type: `string`. RouterOS `udp-src-port`.
* `vlan_id` - (Optional) Type: `string`. RouterOS `vlan-id`.
* `vlan_priority` - (Optional) Type: `string`. RouterOS `vlan-priority`.
* `vlan_protocol` - (Optional) Type: `string`. RouterOS `vlan-protocol`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `assumed_dscp_ecn` - (Read-only) Type: `string`. RouterOS `assumed-dscp-ecn`.
* `assumed_dst` - (Read-only) Type: `string`. RouterOS `assumed-dst`.
* `assumed_dst_port` - (Read-only) Type: `string`. RouterOS `assumed-dst-port`.
* `assumed_flow_label` - (Read-only) Type: `string`. RouterOS `assumed-flow-label`.
* `assumed_frag_offset` - (Read-only) Type: `string`. RouterOS `assumed-frag-offset`.
* `assumed_header` - (Read-only) Type: `string`. RouterOS `assumed-header`.
* `assumed_interface` - (Read-only) Type: `string`. RouterOS `assumed-interface`.
* `assumed_ip_id` - (Read-only) Type: `string`. RouterOS `assumed-ip-id`.
* `assumed_next_header` - (Read-only) Type: `string`. RouterOS `assumed-next-header`.
* `assumed_port` - (Read-only) Type: `string`. RouterOS `assumed-port`.
* `assumed_priority` - (Read-only) Type: `string`. RouterOS `assumed-priority`.
* `assumed_protocol` - (Read-only) Type: `string`. RouterOS `assumed-protocol`.
* `assumed_src` - (Read-only) Type: `string`. RouterOS `assumed-src`.
* `assumed_src_port` - (Read-only) Type: `string`. RouterOS `assumed-src-port`.
* `assumed_tcp_ack` - (Read-only) Type: `string`. RouterOS `assumed-tcp-ack`.
* `assumed_tcp_data_offset` - (Read-only) Type: `string`. RouterOS `assumed-tcp-data-offset`.
* `assumed_tcp_dst_port` - (Read-only) Type: `string`. RouterOS `assumed-tcp-dst-port`.
* `assumed_tcp_flags` - (Read-only) Type: `string`. RouterOS `assumed-tcp-flags`.
* `assumed_tcp_src_port` - (Read-only) Type: `string`. RouterOS `assumed-tcp-src-port`.
* `assumed_tcp_syn` - (Read-only) Type: `string`. RouterOS `assumed-tcp-syn`.
* `assumed_tcp_urgent_pointer` - (Read-only) Type: `string`. RouterOS `assumed-tcp-urgent-pointer`.
* `assumed_tcp_window_size` - (Read-only) Type: `string`. RouterOS `assumed-tcp-window-size`.
* `assumed_traffic_class` - (Read-only) Type: `string`. RouterOS `assumed-traffic-class`.
* `assumed_ttl` - (Read-only) Type: `string`. RouterOS `assumed-ttl`.
* `assumed_vlan_id` - (Read-only) Type: `string`. RouterOS `assumed-vlan-id`.
* `dscp_ecn` - (Read-only) Type: `string`. RouterOS `dscp-ecn`.
* `dst` - (Read-only) Type: `string`. RouterOS `dst`.
* `dst_port` - (Read-only) Type: `string`. RouterOS `dst-port`.
* `flow_label` - (Read-only) Type: `string`. RouterOS `flow-label`.
* `frag_offset` - (Read-only) Type: `string`. RouterOS `frag-offset`.
* `gateway` - (Read-only) Type: `string`. RouterOS `gateway`.
* `header` - (Read-only) Type: `string`. RouterOS `header`.
* `hop_limit` - (Read-only) Type: `string`. RouterOS `hop-limit`.
* `ip` - (Read-only) Type: `string`. RouterOS `ip`.
* `ipv6` - (Read-only) Type: `string`. RouterOS `ipv6`.
* `mac` - (Read-only) Type: `string`. RouterOS `mac`.
* `next_header` - (Read-only) Type: `string`. RouterOS `next-header`.
* `priority` - (Read-only) Type: `string`. RouterOS `priority`.
* `protocol` - (Read-only) Type: `string`. RouterOS `protocol`.
* `raw` - (Read-only) Type: `string`. RouterOS `raw`.
* `raw_packet_templates` - (Read-only) Type: `string`. RouterOS `raw-packet-templates`.
* `specbyte` - (Read-only) Type: `string`. RouterOS `specbyte`.
* `src` - (Read-only) Type: `string`. RouterOS `src`.
* `src_port` - (Read-only) Type: `string`. RouterOS `src-port`.
* `tcp` - (Read-only) Type: `string`. RouterOS `tcp`.
* `traffic_class` - (Read-only) Type: `string`. RouterOS `traffic-class`.
* `ttl` - (Read-only) Type: `string`. RouterOS `ttl`.
* `udp` - (Read-only) Type: `string`. RouterOS `udp`.
* `vlan` - (Read-only) Type: `string`. RouterOS `vlan`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_tool_traffic_generator_packet_template.example '*3'

# Named router
terraform import routeros_tool_traffic_generator_packet_template.example 'home/*3'

# By name
terraform import routeros_tool_traffic_generator_packet_template.example 'home/my-resource-name'
```
