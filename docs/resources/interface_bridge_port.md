---
subcategory: "Bridge"
page_title: "RouterOS: routeros_interface_bridge_port"
description: |-
  Manages the RouterOS `/interface/bridge/port` menu.
---

# Resource: routeros_interface_bridge_port

Manages the RouterOS `/interface/bridge/port` menu.

## Example Usage

```terraform
resource "routeros_interface_bridge_port" "port_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # auto_isolate = false
  # bpdu_guard = false
  # bridge = "bridge1"
  # broadcast_flood = true
  # edge = "auto"
  # fast_leave = false
  # frame_types = "admit-all"
  # horizon = 0
  # hw = "replace-me"
  # ingress_filtering = true
  # interface = "ether1"
  # internal_path_cost = "replace-me"
  # learn = "auto"
  # multicast_router = "disabled"
  # mvrp_applicant_state = "normal-participant"
  # mvrp_registrar_state = "normal"
  # path_cost = "replace-me"
  # point_to_point = "auto"
  # priority = 128
  # pvid = 0
  # restricted_role = false
  # restricted_tcn = false
  # tag_stacking = false
  # trusted = false
  # trusted_ra = false
  # unknown_multicast_flood = true
  # unknown_unicast_flood = true
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `auto_isolate` - (Optional) Type: `bool`. RouterOS `auto-isolate`.
* `bpdu_guard` - (Optional) Type: `bool`. RouterOS `bpdu-guard`.
* `bridge` - (Optional) Type: `string`. RouterOS `bridge`.
* `broadcast_flood` - (Optional) Type: `bool`. RouterOS `broadcast-flood`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `edge` - (Optional) Type: `string`. RouterOS `edge`.
* `fast_leave` - (Optional) Type: `bool`. RouterOS `fast-leave`.
* `frame_types` - (Optional) Type: `string`. RouterOS `frame-types`.
* `horizon` - (Optional) Type: `string`. Split-horizon group used to isolate ports. A number, or `none` (the default).
* `hw` - (Optional) Type: `string`. RouterOS `hw`.
* `ingress_filtering` - (Optional) Type: `bool`. RouterOS `ingress-filtering`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `internal_path_cost` - (Optional) Type: `string`. RouterOS `internal-path-cost`.
* `learn` - (Optional) Type: `string`. RouterOS `learn`.
* `multicast_router` - (Optional) Type: `string`. RouterOS `multicast-router`.
* `mvrp_applicant_state` - (Optional) Type: `string`. RouterOS `mvrp-applicant-state`.
* `mvrp_registrar_state` - (Optional) Type: `string`. RouterOS `mvrp-registrar-state`.
* `path_cost` - (Optional) Type: `string`. RouterOS `path-cost`.
* `point_to_point` - (Optional) Type: `string`. RouterOS `point-to-point`.
* `priority` - (Optional) Type: `number`. RouterOS `priority`.
* `pvid` - (Optional) Type: `number`. RouterOS `pvid`.
* `restricted_role` - (Optional) Type: `bool`. RouterOS `restricted-role`.
* `restricted_tcn` - (Optional) Type: `bool`. RouterOS `restricted-tcn`.
* `tag_stacking` - (Optional) Type: `bool`. RouterOS `tag-stacking`.
* `trusted` - (Optional) Type: `bool`. RouterOS `trusted`.
* `trusted_dhcpv6` - (Optional) Type: `string`. RouterOS `trusted-dhcpv6`.
* `trusted_ra` - (Optional) Type: `bool`. RouterOS `trusted-ra`.
* `unknown_multicast_flood` - (Optional) Type: `bool`. RouterOS `unknown-multicast-flood`.
* `unknown_unicast_flood` - (Optional) Type: `bool`. RouterOS `unknown-unicast-flood`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `hardware_offload` - (Read-only) Type: `bool`. RouterOS `hardware-offload`.
* `hw_offload` - (Read-only) Type: `bool`. RouterOS `hw-offload`.
* `hw_offload_group` - (Read-only) Type: `string`. RouterOS `hw-offload-group`.
* `inactive` - (Read-only) Type: `bool`. RouterOS `inactive`.
* `parent` - (Read-only) Type: `number`. RouterOS `parent`.
* `port_status` - (Read-only) Type: `string`. RouterOS `port-status`.
* `role` - (Read-only) Type: `string`. RouterOS `role`.
* `status` - (Read-only) Type: `string`. RouterOS `status`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_bridge_port.example '*3'

# Named router
terraform import routeros_interface_bridge_port.example 'home/*3'
```
