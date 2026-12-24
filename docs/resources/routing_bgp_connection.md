---
subcategory: "BGP"
page_title: "RouterOS: routeros_routing_bgp_connection"
description: |-
  Manages the RouterOS `/routing/bgp/connection` menu.
---

# Resource: routeros_routing_bgp_connection

Manages the RouterOS `/routing/bgp/connection` menu.

## Example Usage

```terraform
resource "routeros_routing_bgp_connection" "connection_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # afi = "replace-me"
  # as = "replace-me"
  # connect = "replace-me"
  # hold_time = "replace-me"
  # input_accept_communities = "replace-me"
  # input_accept_ext_communities = "replace-me"
  # input_accept_large_communities = "replace-me"
  # input_accept_nlri = "replace-me"
  # input_affinity = "replace-me"
  # input_filter = "replace-me"
  # input_filter_communities = "replace-me"
  # input_filter_ext_communities = "replace-me"
  # input_filter_large_communities = "replace-me"
  # input_filter_unknown = "replace-me"
  # instance = "replace-me"
  # keepalive_time = "replace-me"
  # listen = "replace-me"
  # local_address = "10.99.0.1"
  # local_port = "443"
  # local_role = "ibgp"
  # multihop = "replace-me"
  # name = "tf-example"
  # nexthop_choice = "replace-me"
  # output_affinity = "replace-me"
  # output_network = "replace-me"
  # output_redistribute = "replace-me"
  # remote_address = "10.99.0.1"
  # remote_as = "replace-me"
  # remote_port = "443"
  # routing_table = "main"
  # tcp_md5_key = "REDACTED"
  # use_bfd = "replace-me"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `afi` - (Optional) Type: `string`. RouterOS `afi`.
* `as` - (Optional) Type: `string`. RouterOS `as`.
* `cisco_vpls_nlri_len_fmt` - (Optional) Type: `string`. RouterOS `cisco-vpls-nlri-len-fmt`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `connect` - (Optional) Type: `string`. RouterOS `connect`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `hold_time` - (Optional) Type: `string`. RouterOS `hold-time`.
* `input_accept_communities` - (Optional) Type: `string`. RouterOS `input.accept-communities`.
* `input_accept_ext_communities` - (Optional) Type: `string`. RouterOS `input.accept-ext-communities`.
* `input_accept_large_communities` - (Optional) Type: `string`. RouterOS `input.accept-large-communities`.
* `input_accept_nlri` - (Optional) Type: `string`. RouterOS `input.accept-nlri`.
* `input_add_path` - (Optional) Type: `string`. RouterOS `input.add-path`.
* `input_affinity` - (Optional) Type: `string`. RouterOS `input.affinity`.
* `input_allow_as` - (Optional) Type: `string`. RouterOS `input.allow-as`.
* `input_attr_error_handling` - (Optional) Type: `string`. RouterOS `input.attr-error-handling`.
* `input_filter` - (Optional) Type: `string`. RouterOS `input.filter`.
* `input_filter_communities` - (Optional) Type: `string`. RouterOS `input.filter-communities`.
* `input_filter_ext_communities` - (Optional) Type: `string`. RouterOS `input.filter-ext-communities`.
* `input_filter_large_communities` - (Optional) Type: `string`. RouterOS `input.filter-large-communities`.
* `input_filter_nlri` - (Optional) Type: `string`. RouterOS `input.filter-nlri`.
* `input_filter_unknown` - (Optional) Type: `string`. RouterOS `input.filter-unknown`.
* `input_limit_process_routes_ipv4` - (Optional) Type: `string`. RouterOS `input.limit-process-routes-ipv4`.
* `input_limit_process_routes_ipv6` - (Optional) Type: `string`. RouterOS `input.limit-process-routes-ipv6`.
* `instance` - (Optional) Type: `string`. RouterOS `instance`.
* `keepalive_time` - (Optional) Type: `string`. RouterOS `keepalive-time`.
* `listen` - (Optional) Type: `string`. RouterOS `listen`.
* `local_address` - (Optional) Type: `string`. RouterOS `local.address`.
* `local_port` - (Optional) Type: `string`. RouterOS `local.port`.
* `local_role` - (Optional) Type: `string`. RouterOS `local.role`.
* `local_ttl` - (Optional) Type: `string`. RouterOS `local.ttl`.
* `multihop` - (Optional) Type: `string`. RouterOS `multihop`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `nexthop_choice` - (Optional) Type: `string`. RouterOS `nexthop-choice`.
* `output_add_path` - (Optional) Type: `string`. RouterOS `output.add-path`.
* `output_affinity` - (Optional) Type: `string`. RouterOS `output.affinity`.
* `output_as_override` - (Optional) Type: `string`. RouterOS `output.as-override`.
* `output_default_originate` - (Optional) Type: `string`. RouterOS `output.default-originate`.
* `output_default_prepend` - (Optional) Type: `string`. RouterOS `output.default-prepend`.
* `output_filter_chain` - (Optional) Type: `string`. RouterOS `output.filter-chain`.
* `output_filter_select` - (Optional) Type: `string`. RouterOS `output.filter-select`.
* `output_keep_sent_attributes` - (Optional) Type: `string`. RouterOS `output.keep-sent-attributes`.
* `output_network` - (Optional) Type: `string`. RouterOS `output.network`.
* `output_network_blackhole` - (Optional) Type: `string`. RouterOS `output.network-blackhole`.
* `output_no_client_to_client_reflection` - (Optional) Type: `string`. RouterOS `output.no-client-to-client-reflection`.
* `output_no_early_cut` - (Optional) Type: `string`. RouterOS `output.no-early-cut`.
* `output_redistribute` - (Optional) Type: `string`. RouterOS `output.redistribute`.
* `output_remove_private_as` - (Optional) Type: `string`. RouterOS `output.remove-private-as`.
* `remote_address` - (Optional) Type: `string`. RouterOS `remote.address`.
* `remote_allowed_as` - (Optional) Type: `string`. RouterOS `remote.allowed-as`.
* `remote_as` - (Optional) Type: `string`. RouterOS `remote.as`.
* `remote_port` - (Optional) Type: `string`. RouterOS `remote.port`.
* `remote_ttl` - (Optional) Type: `string`. RouterOS `remote.ttl`.
* `routing_table` - (Optional) Type: `string`. RouterOS `routing-table`.
* `save_to` - (Optional) Type: `string`. RouterOS `save-to`.
* `tcp_md5_key` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `templates` - (Optional) Type: `string`. RouterOS `templates`.
* `use_bfd` - (Optional) Type: `string`. RouterOS `use-bfd`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `allow_as_in` - (Read-only) Type: `string`. RouterOS `allow-as-in`.
* `as_override` - (Read-only) Type: `string`. RouterOS `as-override`.
* `cisco_vpls_nlri_length_format` - (Read-only) Type: `string`. RouterOS `cisco-vpls-nlri-length-format`.
* `default_originate` - (Read-only) Type: `string`. RouterOS `default-originate`.
* `default_prepend` - (Read-only) Type: `string`. RouterOS `default-prepend`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `ignore_as_path_length` - (Read-only) Type: `string`. RouterOS `ignore-as-path-length`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `keep_sent_attributes` - (Read-only) Type: `string`. RouterOS `keep-sent-attributes`.
* `network_blackhole` - (Read-only) Type: `string`. RouterOS `network-blackhole`.
* `no_client_to_client_reflection` - (Read-only) Type: `string`. RouterOS `no-client-to-client-reflection`.
* `no_early_cut` - (Read-only) Type: `string`. RouterOS `no-early-cut`.
* `output_filter` - (Read-only) Type: `string`. RouterOS `output-filter`.
* `output_selection_policy` - (Read-only) Type: `string`. RouterOS `output-selection-policy`.
* `remote_allow_as` - (Read-only) Type: `string`. RouterOS `remote-allow-as`.
* `remove_private_as` - (Read-only) Type: `string`. RouterOS `remove-private-as`.
* `router_id` - (Read-only) Type: `string`. RouterOS `router-id`.
* `rx_min_ttl` - (Read-only) Type: `string`. RouterOS `rx-min-ttl`.
* `template` - (Read-only) Type: `string`. RouterOS `template`.
* `tx_ttl` - (Read-only) Type: `string`. RouterOS `tx-ttl`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_bgp_connection.example '*3'

# Named router
terraform import routeros_routing_bgp_connection.example 'home/*3'

# By name
terraform import routeros_routing_bgp_connection.example 'home/my-resource-name'
```
