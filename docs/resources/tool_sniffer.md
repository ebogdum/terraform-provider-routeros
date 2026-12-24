---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_sniffer"
description: |-
  Manages the RouterOS `/tool/sniffer` menu.
---

# Resource: routeros_tool_sniffer

Manages the RouterOS `/tool/sniffer` menu.

## Example Usage

```terraform
resource "routeros_tool_sniffer" "sniffer_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # file_limit = 0
  # file_name = "replace-me"
  # filter_cpu = "replace-me"
  # filter_direction = "replace-me"
  # filter_dst_ip_address = "10.99.0.0/24"
  # filter_dst_ipv6_address = "10.99.0.0/24"
  # filter_dst_mac_address = "10.99.0.0/24"
  # filter_dst_port = "443"
  # filter_interface = "replace-me"
  # filter_ip_address = "10.99.0.0/24"
  # filter_ip_protocol = "replace-me"
  # filter_ipv6_address = "10.99.0.0/24"
  # filter_mac_address = "10.99.0.0/24"
  # filter_mac_protocol = "replace-me"
  # filter_operator_between_entries = "replace-me"
  # filter_port = "443"
  # filter_size = "replace-me"
  # filter_src_ip_address = "10.99.0.0/24"
  # filter_src_ipv6_address = "10.99.0.0/24"
  # filter_src_mac_address = "10.99.0.0/24"
  # filter_src_port = "443"
  # filter_stream = false
  # filter_vlan = "replace-me"
  # max_packet_size = 0
  # memory_limit = 0
  # memory_scroll = false
  # only_headers = false
  # quick_rows = 0
  # quick_show_frame = false
  # streaming_enabled = false
  # streaming_server = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `file_limit` - (Optional) Type: `number`. RouterOS `file-limit`.
* `file_name` - (Optional) Type: `string`. RouterOS `file-name`.
* `filter_cpu` - (Optional) Type: `string`. RouterOS `filter-cpu`.
* `filter_direction` - (Optional) Type: `string`. RouterOS `filter-direction`.
* `filter_dst_ip_address` - (Optional) Type: `string`. RouterOS `filter-dst-ip-address`.
* `filter_dst_ipv6_address` - (Optional) Type: `string`. RouterOS `filter-dst-ipv6-address`.
* `filter_dst_mac_address` - (Optional) Type: `string`. RouterOS `filter-dst-mac-address`.
* `filter_dst_port` - (Optional) Type: `string`. RouterOS `filter-dst-port`.
* `filter_interface` - (Optional) Type: `string`. RouterOS `filter-interface`.
* `filter_ip_address` - (Optional) Type: `string`. RouterOS `filter-ip-address`.
* `filter_ip_protocol` - (Optional) Type: `string`. RouterOS `filter-ip-protocol`.
* `filter_ipv6_address` - (Optional) Type: `string`. RouterOS `filter-ipv6-address`.
* `filter_mac_address` - (Optional) Type: `string`. RouterOS `filter-mac-address`.
* `filter_mac_protocol` - (Optional) Type: `string`. RouterOS `filter-mac-protocol`.
* `filter_operator_between_entries` - (Optional) Type: `string`. RouterOS `filter-operator-between-entries`.
* `filter_port` - (Optional) Type: `string`. RouterOS `filter-port`.
* `filter_size` - (Optional) Type: `string`. RouterOS `filter-size`.
* `filter_src_ip_address` - (Optional) Type: `string`. RouterOS `filter-src-ip-address`.
* `filter_src_ipv6_address` - (Optional) Type: `string`. RouterOS `filter-src-ipv6-address`.
* `filter_src_mac_address` - (Optional) Type: `string`. RouterOS `filter-src-mac-address`.
* `filter_src_port` - (Optional) Type: `string`. RouterOS `filter-src-port`.
* `filter_stream` - (Optional) Type: `bool`. RouterOS `filter-stream`.
* `filter_vlan` - (Optional) Type: `string`. RouterOS `filter-vlan`.
* `max_packet_size` - (Optional) Type: `number`. RouterOS `max-packet-size`.
* `memory_limit` - (Optional) Type: `number`. RouterOS `memory-limit`.
* `memory_scroll` - (Optional) Type: `bool`. RouterOS `memory-scroll`.
* `only_headers` - (Optional) Type: `bool`. RouterOS `only-headers`.
* `quick_rows` - (Optional) Type: `number`. RouterOS `quick-rows`.
* `quick_show_frame` - (Optional) Type: `bool`. RouterOS `quick-show-frame`.
* `streaming_enabled` - (Optional) Type: `bool`. RouterOS `streaming-enabled`.
* `streaming_server` - (Optional) Type: `string`. RouterOS `streaming-server`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `running` - (Read-only) Type: `bool`. RouterOS `running`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_tool_sniffer.this 'home'
```
