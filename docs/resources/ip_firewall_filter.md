---
subcategory: "Firewall"
page_title: "RouterOS: routeros_ip_firewall_filter"
description: |-
  Manages the RouterOS `/ip/firewall/filter` menu.
---

# Resource: routeros_ip_firewall_filter

IP firewall filter rule, ordered one of two ways.

`position` is a top-down sort key (not an identity), ordering this rule only against other rules
created or changed in the same apply. It is kept in Terraform state only. When you add a rule to an
existing chain, use `routeros_rule_order` to place it.

`place_before` takes a RouterOS `.id` and orders the rule against any rule on the device, including
one owned by a different Terraform state or shipped as a RouterOS default. The two are mutually
exclusive.

Safety: refuses an unconditional `chain=input`/`forward` `action=drop|reject|tarpit` rule unless
`lockout_ack = true`. Note that the guard reads a rule's own content, not its position: a rule that
passes it can still be placed above an accept rule that Terraform does not manage.

## Example Usage

```terraform
resource "routeros_ip_firewall_filter" "filter_example" {
  # router = "my-router"  # which router to target; omit for the default
  action = "accept"
  chain = "forward"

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
  # nth = "replace-me"
  # out_bridge_port = "443"
  # out_bridge_port_list = "replace-me"
  # out_interface = "ether1"
  # out_interface_list = "LAN"
  # packet_mark = "replace-me"
  # packet_size = "replace-me"
  # per_connection_classifier = "replace-me"
  # port = "443"
  # priority = "replace-me"
  # protocol = "replace-me"
  # psd = "replace-me"
  # random = "replace-me"
  # realm = "replace-me"
  # reject_with = "replace-me"
  # routing_mark = "replace-me"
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

  Two limits worth knowing. The anchor is resolved once, when `place_before` changes: if someone reorders the chain by hand, or a rule is inserted between the anchor and this one, the next plan reports no changes. And RouterOS reuses an `.id` after the rule holding it is deleted, so a stored anchor can come to name a different rule. Pin the anchor with a data-source lookup on a stable field such as `comment` rather than hardcoding an `.id`.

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
* `lockout_ack` - (Optional) Type: `bool`. Acknowledge that this rule may sever management traffic (required for unconditional input/forward drop/reject/tarpit rules with no match).
* `log` - (Optional) Type: `string`. RouterOS `log`.
* `log_prefix` - (Optional) Type: `string`. RouterOS `log-prefix`.
* `nth` - (Optional) Type: `string`. RouterOS `nth`.
* `out_bridge_port` - (Optional) Type: `string`. RouterOS `out-bridge-port`.
* `out_bridge_port_list` - (Optional) Type: `string`. RouterOS `out-bridge-port-list`.
* `out_interface` - (Optional) Type: `string`. RouterOS `out-interface`.
* `out_interface_list` - (Optional) Type: `string`. RouterOS `out-interface-list`.
* `p2p` - (Optional) Type: `string`. RouterOS `p2p`.
* `packet_mark` - (Optional) Type: `string`. RouterOS `packet-mark`.
* `packet_size` - (Optional) Type: `string`. RouterOS `packet-size`.
* `per_connection_classifier` - (Optional) Type: `string`. RouterOS `per-connection-classifier`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `position` - (Optional) Type: `number`. Sort key among rules that also set `position` and are created or changed in the same apply. Lower goes first. Kept in Terraform state only. To fix the order of existing and new rules together, use `routeros_rule_order`.
* `place_before` - (Optional) Type: `string`. RouterOS `.id` (e.g. `*3`) of an existing rule. Typically resolved via a `data "routeros_ip_firewall_filter"` lookup to move this rule directly before. Unlike `position`, which only orders rules managed by the same apply, this moves the rule on the device relative to any existing rule by its `.id`. Mutually exclusive with `position`.
* `priority` - (Optional) Type: `string`. RouterOS `priority`.
* `protocol` - (Optional) Type: `string`. RouterOS `protocol`.
* `psd` - (Optional) Type: `string`. RouterOS `psd`.
* `random` - (Optional) Type: `string`. RouterOS `random`.
* `realm` - (Optional) Type: `string`. RouterOS `realm`.
* `reject_with` - (Optional) Type: `string`. RouterOS `reject-with`.
* `routing_mark` - (Optional) Type: `string`. RouterOS `routing-mark`.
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
terraform import routeros_ip_firewall_filter.example '*3'

# Named router
terraform import routeros_ip_firewall_filter.example 'home/*3'
```
