---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet_switch"
description: |-
  Manages the RouterOS `/interface/ethernet/switch` menu.
---

# Resource: routeros_interface_ethernet_switch

Manages the RouterOS `/interface/ethernet/switch` menu.

Needs a board with a switch chip. The properties differ between chips.

## Example Usage

```terraform
resource "routeros_interface_ethernet_switch" "switch_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # l3_hw_offloading = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `cpu_flow_control` - (Optional) Type: `string`. Whether the switch sends pause frames to the CPU port.
* `l3_hw_offloading` - (Optional) Type: `string`. Enables or disables Layer 3 Hardware Offloading on the switch chip. Not all switch chips support L3 hardware offloading.
* `mirror_source` - (Optional) Type: `string`. Port whose traffic is mirrored, or `none` (the default).
* `mirror_target` - (Optional) Type: `string`. Port that receives mirrored traffic, or `none` (the default).
* `name` - (Optional) Type: `string`. Switch name as reported by RouterOS, e.g. `switch1`.
* `switch_all_ports` - (Optional) Type: `string`. RouterOS `switch-all-ports`.
* `qos_hw_offloading` - (Optional) Type: `bool`. RouterOS `qos-hw-offloading`.
* `rspan` - (Optional) Type: `bool`. RouterOS `rspan`.
* `rspan_egress_vlan_id` - (Optional) Type: `string`. RouterOS `rspan-egress-vlan-id`.
* `rspan_ingress_vlan_id` - (Optional) Type: `string`. RouterOS `rspan-ingress-vlan-id`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `autorestart` - (Read-only) Type: `string`. Automatically restarts the l3hw driver in case of an error. Otherwise, if an error occurs,   l3-hw-offloading   gets disabled, and the error code is displayed in the switch settings and   #monitor . Autorestart does not work for system failures, such as OOM (Out Of Memory).
* `fasttrack_hw` - (Read-only) Type: `string`. Enables or disables FastTrack HW Offloading. Keep it enabled unless HW TCAM memory reservation is required, e.g., for dynamic switch ACL rules creation. Not all switch chips support FastTrack HW Offloading (see   hw-supports-fasttrack ).
* `icmp_reply_on_error` - (Read-only) Type: `string`. Since the hardware cannot send ICMP messages, the packet must be redirected to the CPU to send an ICMP reply in case of an error (e.g., "Time Exceeded", "Fragmentation required", etc.). Enabling icmp-reply-on-error   helps with network diagnostics but may open potential vulnerabilities for DDoS attacks. Disabling icmp-reply-on-error silently drops the packets on the hardware level in case of an error.
* `ipv6_hw` - (Read-only) Type: `string`. Enables or disables IPv6 Hardware Offloading. Since IPv6 routes occupy a lot of HW memory, enable it only if IPv6 traffic speed is significant enough to benefit from hardware routing.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_ethernet_switch.example '*3'

# Named router
terraform import routeros_interface_ethernet_switch.example 'home/*3'

# By name
terraform import routeros_interface_ethernet_switch.example 'home/my-resource-name'
```
