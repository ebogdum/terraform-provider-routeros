---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_pimsm_interface_template"
description: |-
  Manages the RouterOS `/routing/pimsm/interface-template` menu.
---

# Resource: routeros_routing_pimsm_interface_template

Manages the RouterOS `/routing/pimsm/interface-template` menu.

Needs an existing PIM-SM instance.

## Example Usage

```terraform
resource "routeros_routing_pimsm_interface_template" "interface_template_example" {
  # router = "my-router"  # which router to target; omit for the default
  disabled = false

  # Optional attributes (uncomment as needed):
  # hello_delay = "replace-me"
  # hello_period = "replace-me"
  # instance = "replace-me"
  # interfaces = "replace-me"
  # join_prune_period = "replace-me"
  # join_tracking_support = "replace-me"
  # override_interval = "replace-me"
  # priority = "replace-me"
  # propagation_delay = "replace-me"
  # source_addresses = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `hello_delay` - (Optional) Type: `string`. RouterOS `hello-delay`.
* `hello_period` - (Optional) Type: `string`. RouterOS `hello-period`.
* `instance` - (Optional) Type: `string`. RouterOS `instance`.
* `interfaces` - (Optional) Type: `string`. RouterOS `interfaces`.
* `join_prune_period` - (Optional) Type: `string`. RouterOS `join-prune-period`.
* `join_tracking_support` - (Optional) Type: `string`. RouterOS `join-tracking-support`.
* `override_interval` - (Optional) Type: `string`. RouterOS `override-interval`.
* `priority` - (Optional) Type: `string`. RouterOS `priority`.
* `propagation_delay` - (Optional) Type: `string`. RouterOS `propagation-delay`.
* `source_addresses` - (Optional) Type: `string`. RouterOS `source-addresses`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_routing_pimsm_interface_template.example '*3'

# Named router
terraform import routeros_routing_pimsm_interface_template.example 'home/*3'
```
