---
subcategory: "BGP"
page_title: "RouterOS: routeros_routing_bgp_template"
description: |-
  Manages the RouterOS `/routing/bgp/template` menu.
---

# Resource: routeros_routing_bgp_template

Manages the RouterOS `/routing/bgp/template` menu.

## Example Usage

```terraform
resource "routeros_routing_bgp_template" "template_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # afi = "replace-me"
  # as = "65000"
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
  # keepalive_time = "replace-me"
  # multihop = "replace-me"
  # nexthop_choice = "replace-me"
  # output_affinity = "replace-me"
  # output_network = "replace-me"
  # output_redistribute = "replace-me"
  # routing_table = "main"
  # templates = "replace-me"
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
* `keepalive_time` - (Optional) Type: `string`. RouterOS `keepalive-time`.
* `multihop` - (Optional) Type: `string`. RouterOS `multihop`.
* `name` - (Required) Type: `string`. RouterOS `name`.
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
* `routing_table` - (Optional) Type: `string`. RouterOS `routing-table`.
* `save_to` - (Optional) Type: `string`. RouterOS `save-to`.
* `templates` - (Optional) Type: `string`. RouterOS `templates`.
* `use_bfd` - (Optional) Type: `string`. RouterOS `use-bfd`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `allow_as_in` - (Read-only) Type: `string`. RouterOS `allow-as-in`.
* `as_override` - (Read-only) Type: `string`. RouterOS `as-override`.
* `cisco_vpls_nlri_length_format` - (Read-only) Type: `string`. RouterOS `cisco-vpls-nlri-length-format`.
* `cluster_id` - (Read-only) Type: `string`. RouterOS `cluster-id`.
* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `default_originate` - (Read-only) Type: `string`. RouterOS `default-originate`.
* `default_prepend` - (Read-only) Type: `string`. RouterOS `default-prepend`.
* `ignore_as_path_length` - (Read-only) Type: `string`. RouterOS `ignore-as-path-length`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `keep_sent_attributes` - (Read-only) Type: `string`. RouterOS `keep-sent-attributes`.
* `no_client_to_client_reflection` - (Read-only) Type: `string`. RouterOS `no-client-to-client-reflection`.
* `no_early_cut` - (Read-only) Type: `string`. RouterOS `no-early-cut`.
* `output_filter` - (Read-only) Type: `string`. RouterOS `output-filter`.
* `output_selection_policy` - (Read-only) Type: `string`. RouterOS `output-selection-policy`.
* `remove_private_as` - (Read-only) Type: `string`. RouterOS `remove-private-as`.
* `router_id` - (Read-only) Type: `string`. RouterOS `router-id`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_bgp_template.example '*3'

# Named router
terraform import routeros_routing_bgp_template.example 'home/*3'

# By name
terraform import routeros_routing_bgp_template.example 'home/my-resource-name'
```
