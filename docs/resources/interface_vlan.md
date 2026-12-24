---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_vlan"
description: |-
  Manages the RouterOS `/interface/vlan` menu.
---

# Resource: routeros_interface_vlan

Manages the RouterOS `/interface/vlan` menu.

## Example Usage

```terraform
resource "routeros_interface_vlan" "vlan_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"
  name = "tf-example"
  vlan_id = "100"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # arp = "replace-me"
  # arp_timeout = "replace-me"
  # mtu = "replace-me"
  # mvrp = "replace-me"
  # use_service_tag = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `arp` - (Optional) Type: `string`. Address Resolution Protocol setting disabled   - the interface will not use ARP enabled   - the interface will use ARP local-proxy-arp   -     the router performs proxy ARP on the interface and sends replies to the same interface proxy-arp   -   the router performs proxy ARP on the interface and sends replies to other interfaces reply-only   - the interface will only reply to requests originated from matching IP address/MAC address combinations which are entered as static entries in the   IP/ARP   table. No dynamic entries will be automatically stored in the   IP/ARP   table. Therefore for communications to be successful, a valid static entry must already exist.
* `arp_timeout` - (Optional) Type: `string`. How long the ARP record is kept in the ARP table after no packets are received from IP. Value   auto   equals to the value of   arp-timeout   in   IP/Settings, default is 30s.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Required) Type: `string`. Name of the interface on top of which VLAN will work. Adding a VLAN interface to a bridge with vlan-filtering enabled will automatically tag the bridge interface as a member port. A dynamic entry with the comment "added by vlan on bridge" will appear under the /interface/bridge/vlan menu.
* `loop_protect` - (Optional) Type: `string`. Loop protection: `default`, `on` or `off`.
* `loop_protect_disable_time` - (Optional) Type: `string`. How long the interface stays disabled after a loop is detected. `0s` disables the timeout.
* `loop_protect_send_interval` - (Optional) Type: `string`. Interval between loop-protect probe packets.
* `mtu` - (Optional) Type: `string`. Layer3 Maximum transmission unit
* `mvrp` - (Optional) Type: `string`. Specifies whether this VLAN should declare its attributes through Multiple VLAN Registration Protocol (MVRP) as an applicant. Its main use case is for VLANs that is created on Ethernet interface (such as a "router on a stick" setup) that is connected to a bridge supporting MVRP . Enabling this option on a VLAN interface that is already part of an MVRP-enabled bridge has no effect, as the bridge manages MVRP in that case.   This property only has an effect when use-service-tag   is disabled .
* `name` - (Required) Type: `string`. Interface name
* `use_service_tag` - (Optional) Type: `string`. IEEE 802.1ad compatible Service Tag
* `vlan_id` - (Required) Type: `string`. Virtual LAN identifier or tag that is used to distinguish VLANs. Must be equal for all computers that belong to the same VLAN.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_vlan.example '*3'

# Named router
terraform import routeros_interface_vlan.example 'home/*3'

# By name
terraform import routeros_interface_vlan.example 'home/my-resource-name'
```
