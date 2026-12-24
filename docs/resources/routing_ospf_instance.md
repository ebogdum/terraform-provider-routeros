---
subcategory: "OSPF"
page_title: "RouterOS: routeros_routing_ospf_instance"
description: |-
  Manages the RouterOS `/routing/ospf/instance` menu.
---

# Resource: routeros_routing_ospf_instance

Manages the RouterOS `/routing/ospf/instance` menu.

## Example Usage

```terraform
resource "routeros_routing_ospf_instance" "instance_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # domain_id = "replace-me"
  # domain_tag = "replace-me"
  # mpls_te_address = "10.99.0.0/24"
  # mpls_te_area = "replace-me"
  # name = "tf-example"
  # originate_default = "replace-me"
  # out_filter_select = "replace-me"
  # redistribute = "replace-me"
  # router_id = "replace-me"
  # routing_table = "main"
  # version = "2"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `domain_id` - (Optional) Type: `string`. RouterOS `domain-id`.
* `domain_tag` - (Optional) Type: `string`. RouterOS `domain-tag`.
* `in_filter_chain` - (Optional) Type: `string`. RouterOS `in-filter-chain`.
* `mpls_te_address` - (Optional) Type: `string`. RouterOS `mpls-te-address`.
* `mpls_te_area` - (Optional) Type: `string`. RouterOS `mpls-te-area`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `originate_default` - (Optional) Type: `string`. RouterOS `originate-default`.
* `out_filter_chain` - (Optional) Type: `string`. RouterOS `out-filter-chain`.
* `out_filter_select` - (Optional) Type: `string`. RouterOS `out-filter-select`.
* `redistribute` - (Optional) Type: `string`. RouterOS `redistribute`.
* `router_id` - (Optional) Type: `string`. RouterOS `router-id`.
* `routing_table` - (Optional) Type: `string`. RouterOS `routing-table`.
* `use_dn` - (Optional) Type: `string`. RouterOS `use-dn`.
* `version` - (Optional) Type: `string`. RouterOS `version`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `in_filter` - (Read-only) Type: `string`. RouterOS `in-filter`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `out_filter` - (Read-only) Type: `string`. RouterOS `out-filter`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_ospf_instance.example '*3'

# Named router
terraform import routeros_routing_ospf_instance.example 'home/*3'

# By name
terraform import routeros_routing_ospf_instance.example 'home/my-resource-name'
```
