---
subcategory: "Bridge"
page_title: "RouterOS: routeros_interface_bridge"
description: |-
  Manages the RouterOS `/interface/bridge` menu.
---

# Resource: routeros_interface_bridge

Manages the RouterOS `/interface/bridge` menu.

## Example Usage

```terraform
resource "routeros_interface_bridge" "bridge_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # admin_mac = "replace-me"
  # ageing_time = "300"
  # arp = "enabled"
  # arp_timeout = "1h"
  # auto_mac = false
  # dhcp_snooping = false
  # ether_type = "0x8100"
  # fast_forward = true
  # forward_delay = "15"
  # frame_types = "admit-all"
  # igmp_snooping = false
  # igmp_version = "2"
  # ingress_filtering = true
  # last_member_interval = "100"
  # last_member_query_count = 2
  # max_hops = 20
  # max_learned_entries = "unlimited"
  # max_message_age = "20"
  # membership_interval = "26000"
  # mlag_heartbeat = "1h"
  # mlag_peer_port = "443"
  # mlag_priority = 0
  # mld_version = "1"
  # mtu = 0
  # multicast_querier = false
  # multicast_router = "temporary-query"
  # mvrp = false
  # name = "tf-example"
  # port_cost_mode = "long"
  # priority = 32768
  # protocol_mode = "rstp"
  # pvid = 0
  # querier_interval = "25500"
  # query_interval = "12500"
  # query_response_interval = "1000"
  # ra_guard = false
  # region_name = "replace-me"
  # region_revision = 0
  # startup_query_count = 2
  # startup_query_interval = "3125"
  # transmit_hold_count = 6
  # vlan_filtering = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `admin_mac` - (Optional) Type: `string`. RouterOS `admin-mac`.
* `ageing_time` - (Optional) Type: `string`. RouterOS `ageing-time`.
* `arp` - (Optional) Type: `string`. RouterOS `arp`.
* `arp_timeout` - (Optional) Type: `string`. RouterOS `arp-timeout`.
* `auto_mac` - (Optional) Type: `bool`. RouterOS `auto-mac`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `dhcp_agent_circuit_id` - (Optional) Type: `string`. RouterOS `dhcp-agent-circuit-id`.
* `dhcp_agent_remote_id` - (Optional) Type: `string`. RouterOS `dhcp-agent-remote-id`.
* `dhcp_snooping` - (Optional) Type: `bool`. RouterOS `dhcp-snooping`.
* `dhcpv6_agent_circuit_id` - (Optional) Type: `string`. RouterOS `dhcpv6-agent-circuit-id`.
* `dhcpv6_agent_remote_id` - (Optional) Type: `string`. RouterOS `dhcpv6-agent-remote-id`.
* `dhcpv6_snooping` - (Optional) Type: `string`. RouterOS `dhcpv6-snooping`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `ether_type` - (Optional) Type: `string`. RouterOS `ether-type`.
* `fast_forward` - (Optional) Type: `bool`. RouterOS `fast-forward`.
* `forward_delay` - (Optional) Type: `string`. RouterOS `forward-delay`.
* `forward_reserved_addresses` - (Optional) Type: `string`. RouterOS `forward-reserved-addresses`.
* `frame_types` - (Optional) Type: `string`. RouterOS `frame-types`.
* `igmp_snooping` - (Optional) Type: `bool`. RouterOS `igmp-snooping`.
* `igmp_version` - (Optional) Type: `string`. RouterOS `igmp-version`.
* `ingress_filtering` - (Optional) Type: `bool`. RouterOS `ingress-filtering`.
* `last_member_interval` - (Optional) Type: `string`. RouterOS `last-member-interval`.
* `last_member_query_count` - (Optional) Type: `number`. RouterOS `last-member-query-count`.
* `max_hops` - (Optional) Type: `number`. RouterOS `max-hops`.
* `max_learned_entries` - (Optional) Type: `string`. RouterOS `max-learned-entries`.
* `max_message_age` - (Optional) Type: `string`. RouterOS `max-message-age`.
* `membership_interval` - (Optional) Type: `string`. RouterOS `membership-interval`.
* `mlag_heartbeat` - (Optional) Type: `string`. RouterOS `mlag-heartbeat`.
* `mlag_peer_port` - (Optional) Type: `string`. RouterOS `mlag-peer-port`.
* `mlag_priority` - (Optional) Type: `number`. RouterOS `mlag-priority`.
* `mld_version` - (Optional) Type: `string`. RouterOS `mld-version`.
* `mtu` - (Optional) Type: `string`. Bridge MTU. A number, or `auto` (the default) to follow the smallest port MTU.
* `multicast_querier` - (Optional) Type: `bool`. RouterOS `multicast-querier`.
* `multicast_router` - (Optional) Type: `string`. RouterOS `multicast-router`.
* `mvrp` - (Optional) Type: `bool`. RouterOS `mvrp`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `port_cost_mode` - (Optional) Type: `string`. RouterOS `port-cost-mode`.
* `priority` - (Optional) Type: `number`. RouterOS `priority`.
* `protocol_mode` - (Optional) Type: `string`. RouterOS `protocol-mode`.
* `pvid` - (Optional) Type: `number`. RouterOS `pvid`.
* `querier_interval` - (Optional) Type: `string`. RouterOS `querier-interval`.
* `query_interval` - (Optional) Type: `string`. RouterOS `query-interval`.
* `query_response_interval` - (Optional) Type: `string`. RouterOS `query-response-interval`.
* `ra_guard` - (Optional) Type: `bool`. RouterOS `ra-guard`.
* `region_name` - (Optional) Type: `string`. RouterOS `region-name`.
* `region_revision` - (Optional) Type: `number`. RouterOS `region-revision`.
* `startup_query_count` - (Optional) Type: `number`. RouterOS `startup-query-count`.
* `startup_query_interval` - (Optional) Type: `string`. RouterOS `startup-query-interval`.
* `transmit_hold_count` - (Optional) Type: `number`. RouterOS `transmit-hold-count`.
* `vlan_filtering` - (Optional) Type: `bool`. RouterOS `vlan-filtering`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `active_role` - (Read-only) Type: `string`. RouterOS `active-role`.
* `add_dhcp_option_82` - (Read-only) Type: `bool`. RouterOS `add-dhcp-option-82`.
* `admin_mac_address` - (Read-only) Type: `string`. RouterOS `admin-mac-address`.
* `dumb` - (Read-only) Type: `string`. RouterOS `dumb`.
* `forward_reserved` - (Read-only) Type: `bool`. RouterOS `forward-reserved`.
* `fp_tx_rx_packet_rate` - (Read-only) Type: `string`. RouterOS `fp-tx-rx-packet-rate`.
* `fp_tx_rx_rate` - (Read-only) Type: `string`. RouterOS `fp-tx-rx-rate`.
* `heartbeat` - (Read-only) Type: `string`. RouterOS `heartbeat`.
* `igmp` - (Read-only) Type: `string`. RouterOS `igmp`.
* `mac_address` - (Read-only) Type: `string`. RouterOS `mac-address`.
* `mstp` - (Read-only) Type: `string`. RouterOS `mstp`.
* `peer_port` - (Read-only) Type: `string`. RouterOS `peer-port`.
* `state` - (Read-only) Type: `string`. RouterOS `state`.
* `status` - (Read-only) Type: `number`. RouterOS `status`.
* `tx_rx_packet_rate` - (Read-only) Type: `string`. RouterOS `tx-rx-packet-rate`.
* `tx_rx_rate` - (Read-only) Type: `string`. RouterOS `tx-rx-rate`.
* `type` - (Read-only) Type: `string`. RouterOS `type`.
* `vlan` - (Read-only) Type: `string`. RouterOS `vlan`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_bridge.example '*3'

# Named router
terraform import routeros_interface_bridge.example 'home/*3'

# By name
terraform import routeros_interface_bridge.example 'home/my-resource-name'
```
