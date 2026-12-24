---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_mesh"
description: |-
  Manages the RouterOS `/interface/mesh` menu.
---

# Resource: routeros_interface_mesh

Manages the RouterOS `/interface/mesh` menu.

## Example Usage

```terraform
resource "routeros_interface_mesh" "mesh_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # arp = "enabled"
  # arp_timeout = "1h"
  # mesh_portal = false
  # mtu = 1500
  # reoptimize_paths = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `admin_mac` - (Optional) Type: `string`. RouterOS `admin-mac`.
* `arp` - (Optional) Type: `string`. RouterOS `arp`.
* `arp_timeout` - (Optional) Type: `string`. RouterOS `arp-timeout`.
* `auto_mac` - (Optional) Type: `string`. RouterOS `auto-mac`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `hwmp_default_hoplimit` - (Optional) Type: `string`. RouterOS `hwmp-default-hoplimit`.
* `hwmp_prep_lifetime` - (Optional) Type: `string`. RouterOS `hwmp-prep-lifetime`.
* `hwmp_preq_destination_only` - (Optional) Type: `string`. RouterOS `hwmp-preq-destination-only`.
* `hwmp_preq_reply_and_forward` - (Optional) Type: `string`. RouterOS `hwmp-preq-reply-and-forward`.
* `hwmp_preq_retries` - (Optional) Type: `string`. RouterOS `hwmp-preq-retries`.
* `hwmp_preq_waiting_time` - (Optional) Type: `string`. RouterOS `hwmp-preq-waiting-time`.
* `hwmp_rann_interval` - (Optional) Type: `string`. RouterOS `hwmp-rann-interval`.
* `hwmp_rann_lifetime` - (Optional) Type: `string`. RouterOS `hwmp-rann-lifetime`.
* `hwmp_rann_propagation_delay` - (Optional) Type: `string`. RouterOS `hwmp-rann-propagation-delay`.
* `mesh_portal` - (Optional) Type: `bool`. RouterOS `mesh-portal`.
* `mtu` - (Optional) Type: `number`. RouterOS `mtu`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `reoptimize_paths` - (Optional) Type: `bool`. RouterOS `reoptimize-paths`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `admin_mac_address` - (Read-only) Type: `string`. RouterOS `admin-mac-address`.
* `default_hoplimit` - (Read-only) Type: `number`. RouterOS `default-hoplimit`.
* `mac_address` - (Read-only) Type: `string`. RouterOS `mac-address`.
* `mesh_traceroute` - (Read-only) Type: `string`. RouterOS `mesh-traceroute`.
* `prep_lifetime` - (Read-only) Type: `string`. RouterOS `prep-lifetime`.
* `preq_destination_only` - (Read-only) Type: `bool`. RouterOS `preq-destination-only`.
* `preq_reply_and_forward` - (Read-only) Type: `bool`. RouterOS `preq-reply-and-forward`.
* `preq_retries` - (Read-only) Type: `number`. RouterOS `preq-retries`.
* `preq_waiting_time` - (Read-only) Type: `number`. RouterOS `preq-waiting-time`.
* `rann_interval` - (Read-only) Type: `string`. RouterOS `rann-interval`.
* `rann_lifetime` - (Read-only) Type: `string`. RouterOS `rann-lifetime`.
* `rann_propagation_delay` - (Read-only) Type: `number`. RouterOS `rann-propagation-delay`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_mesh.example '*3'

# Named router
terraform import routeros_interface_mesh.example 'home/*3'

# By name
terraform import routeros_interface_mesh.example 'home/my-resource-name'
```
