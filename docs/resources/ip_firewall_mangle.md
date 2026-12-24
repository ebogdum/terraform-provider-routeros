---
subcategory: "Firewall"
page_title: "RouterOS: routeros_ip_firewall_mangle"
description: |-
  Manages the RouterOS `/ip/firewall/mangle` menu.
---

# Resource: routeros_ip_firewall_mangle

Manages the RouterOS `/ip/firewall/mangle` menu.

`position` orders the rules of one apply. Use `routeros_rule_order` to fix the order of the whole chain.

## Example Usage

```terraform
resource "routeros_ip_firewall_mangle" "mangle_example" {
  # router = "my-router"  # which router to target; omit for the default
  action = "accept"
  chain = "prerouting"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address_list = "replace-me"
  # address_list_timeout = "replace-me"
  # connection_bytes = "replace-me"
  # connection_limit = "replace-me"
  # connection_mark = "replace-me"
  # connection_nat_state = "replace-me"
  # connection_rate = "replace-me"
  # connection_state = "replace-me"
  # connection_type = "replace-me"
  # content = "replace-me"
  # dscp = "replace-me"
  # dst_address = "10.99.0.0/24"
  # dst_address_list = "my-list"
  # dst_address_type = "replace-me"
  # dst_limit = "replace-me"
  # dst_port = "443"
  # fragment = "replace-me"
  # hotspot = "replace-me"
  # icmp_options = "replace-me"
  # in_bridge_port = "443"
  # in_bridge_port_list = "replace-me"
  # in_interface = "ether1"
  # in_interface_list = "LAN"
  # ingress_priority = "replace-me"
  # ipsec_policy = "replace-me"
  # ipv4_options = "replace-me"
  # jump_target = "replace-me"
  # layer7_protocol = "replace-me"
  # limit = "replace-me"
  # log = "replace-me"
  # log_prefix = "replace-me"
  # new_connection_mark = "replace-me"
  # new_dscp = "replace-me"
  # new_mss = "replace-me"
  # new_packet_mark = "replace-me"
  # new_priority = "replace-me"
  # new_routing_mark = "replace-me"
  # new_ttl = "replace-me"
  # nth = "replace-me"
  # out_bridge_port = "443"
  # out_bridge_port_list = "replace-me"
  # out_interface = "ether1"
  # out_interface_list = "LAN"
  # packet_mark = "replace-me"
  # packet_size = "replace-me"
  # passthrough = "replace-me"
  # per_connection_classifier = "replace-me"
  # port = "443"
  # priority = "replace-me"
  # protocol = "replace-me"
  # psd = "replace-me"
  # random = "replace-me"
  # realm = "replace-me"
  # route_dst = "replace-me"
  # routing_mark = "replace-me"
  # sniff_id = "replace-me"
  # sniff_target = "replace-me"
  # sniff_target_port = "443"
  # src_address = "10.99.0.0/24"
  # src_address_list = "my-list"
  # src_address_type = "replace-me"
  # src_mac_address = "10.99.0.0/24"
  # src_port = "443"
  # tcp_flags = "replace-me"
  # tcp_mss = "replace-me"
  # time = "replace-me"
  # tls_host = "replace-me"
  # ttl = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `action` - (Required) Type: `string`. RouterOS `action`.
* `address_list` - (Optional) Type: `string`. RouterOS `address-list`.
* `address_list_timeout` - (Optional) Type: `string`. RouterOS `address-list-timeout`.
* `chain` - (Required) Type: `string`. RouterOS `chain`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `connection_bytes` - (Optional) Type: `string`. RouterOS `connection-bytes`.
* `connection_limit` - (Optional) Type: `string`. RouterOS `connection-limit`.
* `connection_mark` - (Optional) Type: `string`. RouterOS `connection-mark`.
* `connection_nat_state` - (Optional) Type: `string`. RouterOS `connection-nat-state`.
* `connection_rate` - (Optional) Type: `string`. RouterOS `connection-rate`.
* `connection_state` - (Optional) Type: `string`. RouterOS `connection-state`.
* `connection_type` - (Optional) Type: `string`. RouterOS `connection-type`.
* `content` - (Optional) Type: `string`. RouterOS `content`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dscp` - (Optional) Type: `string`. RouterOS `dscp`.
* `dst_address` - (Optional) Type: `string`. RouterOS `dst-address`.
* `dst_address_list` - (Optional) Type: `string`. RouterOS `dst-address-list`.
* `dst_address_type` - (Optional) Type: `string`. RouterOS `dst-address-type`.
* `dst_limit` - (Optional) Type: `string`. RouterOS `dst-limit`.
* `dst_port` - (Optional) Type: `string`. RouterOS `dst-port`.
* `fragment` - (Optional) Type: `string`. RouterOS `fragment`.
* `hotspot` - (Optional) Type: `string`. RouterOS `hotspot`.
* `icmp_options` - (Optional) Type: `string`. RouterOS `icmp-options`.
* `in_bridge_port` - (Optional) Type: `string`. RouterOS `in-bridge-port`.
* `in_bridge_port_list` - (Optional) Type: `string`. RouterOS `in-bridge-port-list`.
* `in_interface` - (Optional) Type: `string`. RouterOS `in-interface`.
* `in_interface_list` - (Optional) Type: `string`. RouterOS `in-interface-list`.
* `ingress_priority` - (Optional) Type: `string`. RouterOS `ingress-priority`.
* `ipsec_policy` - (Optional) Type: `string`. RouterOS `ipsec-policy`.
* `ipv4_options` - (Optional) Type: `string`. RouterOS `ipv4-options`.
* `jump_target` - (Optional) Type: `string`. RouterOS `jump-target`.
* `layer7_protocol` - (Optional) Type: `string`. RouterOS `layer7-protocol`.
* `limit` - (Optional) Type: `string`. RouterOS `limit`.
* `log` - (Optional) Type: `string`. RouterOS `log`.
* `log_prefix` - (Optional) Type: `string`. RouterOS `log-prefix`.
* `new_connection_mark` - (Optional) Type: `string`. RouterOS `new-connection-mark`.
* `new_dscp` - (Optional) Type: `string`. RouterOS `new-dscp`.
* `new_mss` - (Optional) Type: `string`. RouterOS `new-mss`.
* `new_packet_mark` - (Optional) Type: `string`. RouterOS `new-packet-mark`.
* `new_priority` - (Optional) Type: `string`. RouterOS `new-priority`.
* `new_routing_mark` - (Optional) Type: `string`. RouterOS `new-routing-mark`.
* `new_ttl` - (Optional) Type: `string`. RouterOS `new-ttl`.
* `nth` - (Optional) Type: `string`. RouterOS `nth`.
* `out_bridge_port` - (Optional) Type: `string`. RouterOS `out-bridge-port`.
* `out_bridge_port_list` - (Optional) Type: `string`. RouterOS `out-bridge-port-list`.
* `out_interface` - (Optional) Type: `string`. RouterOS `out-interface`.
* `out_interface_list` - (Optional) Type: `string`. RouterOS `out-interface-list`.
* `p2p` - (Optional) Type: `string`. RouterOS `p2p`.
* `packet_mark` - (Optional) Type: `string`. RouterOS `packet-mark`.
* `packet_size` - (Optional) Type: `string`. RouterOS `packet-size`.
* `passthrough` - (Optional) Type: `string`. RouterOS `passthrough`.
* `per_connection_classifier` - (Optional) Type: `string`. RouterOS `per-connection-classifier`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `position` - (Optional) Type: `number`. Sort key among rules that also set `position` and are created or changed in the same apply. Lower goes first. Kept in Terraform state only. To fix the order of existing and new rules together, use `routeros_rule_order`.
* `priority` - (Optional) Type: `string`. RouterOS `priority`.
* `protocol` - (Optional) Type: `string`. RouterOS `protocol`.
* `psd` - (Optional) Type: `string`. RouterOS `psd`.
* `random` - (Optional) Type: `string`. RouterOS `random`.
* `realm` - (Optional) Type: `string`. RouterOS `realm`.
* `route_dst` - (Optional) Type: `string`. RouterOS `route-dst`.
* `routing_mark` - (Optional) Type: `string`. RouterOS `routing-mark`.
* `sniff_id` - (Optional) Type: `string`. RouterOS `sniff-id`.
* `sniff_target` - (Optional) Type: `string`. RouterOS `sniff-target`.
* `sniff_target_port` - (Optional) Type: `string`. RouterOS `sniff-target-port`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.
* `src_address_list` - (Optional) Type: `string`. RouterOS `src-address-list`.
* `src_address_type` - (Optional) Type: `string`. RouterOS `src-address-type`.
* `src_mac_address` - (Optional) Type: `string`. RouterOS `src-mac-address`.
* `src_port` - (Optional) Type: `string`. RouterOS `src-port`.
* `tcp_flags` - (Optional) Type: `string`. RouterOS `tcp-flags`.
* `tcp_mss` - (Optional) Type: `string`. RouterOS `tcp-mss`.
* `time` - (Optional) Type: `string`. RouterOS `time`.
* `tls_host` - (Optional) Type: `string`. RouterOS `tls-host`.
* `tos` - (Optional) Type: `string`. RouterOS `tos`.
* `ttl` - (Optional) Type: `string`. RouterOS `ttl`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `bytes` - (Read-only) Type: `string`. RouterOS `bytes`.
* `packets` - (Read-only) Type: `string`. RouterOS `packets`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_firewall_mangle.example '*3'

# Named router
terraform import routeros_ip_firewall_mangle.example 'home/*3'
```
