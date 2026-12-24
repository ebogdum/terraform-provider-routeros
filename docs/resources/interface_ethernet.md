---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_ethernet"
description: |-
  Manages the RouterOS `/interface/ethernet` menu.
---

# Resource: routeros_interface_ethernet

Manages the RouterOS `/interface/ethernet` menu.

Manages one physical port that is already on the router. Ports cannot be added or removed.

## Example Usage

```terraform
resource "routeros_interface_ethernet" "ethernet_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment  = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # advertise = []
  # arp = "disabled"
  # arp_timeout = "1h"
  # combo_mode = "auto"
  # disable_running_check = false
  # fec_mode = "off"
  # ignore_rx_los = false
  # l2_mtu = 0
  # loop_protect = "default"
  # loop_protect_disable_time = "1h"
  # loop_protect_send_interval = "1h"
  # mac_address = "10.99.0.0/24"
  # mtu = 1500
  # name = "tf-example"
  # noautoneg = "replace-me"
  # orig_mac_address = "10.99.0.0/24"
  # poe_out = "off"
  # poe_priority = 0
  # poe_voltage = "auto"
  # power_cycle_interval = "1h"
  # power_cycle_ping_enabled = false
  # rate_select = "low"
  # rx_flow_control = "off"
  # sfp_shutdown_temperature = 0
  # speed = "10m-baset-half"
  # tx_flow_control = "off"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `advertise` - (Optional) Type: `set`. RouterOS `advertise`.
* `arp` - (Optional) Type: `string`. RouterOS `arp`.
* `arp_timeout` - (Optional) Type: `string`. RouterOS `arp-timeout`.
* `auto_negotiation` - (Optional) Type: `bool`. Whether the port negotiates link speed and duplex with its peer. Disable it only when forcing `speed`/`full_duplex` on both ends.
* `bandwidth` - (Optional) Type: `string`. Rx/tx rate limit in `<rx>/<tx>` form, e.g. `unlimited/unlimited` (the default) or `100M/100M`.
* `combo_mode` - (Optional) Type: `string`. RouterOS `combo-mode`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disable_running_check` - (Optional) Type: `bool`. RouterOS `disable-running-check`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `fec_mode` - (Optional) Type: `string`. RouterOS `fec-mode`.
* `ignore_rx_los` - (Optional) Type: `bool`. RouterOS `sfp-ignore-rx-los`.
* `l2mtu` - (Optional) Type: `string`. RouterOS `l2mtu`.
* `loop_protect` - (Optional) Type: `string`. RouterOS `loop-protect`.
* `loop_protect_disable_time` - (Optional) Type: `string`. RouterOS `loop-protect-disable-time`.
* `loop_protect_send_interval` - (Optional) Type: `string`. RouterOS `loop-protect-send-interval`.
* `mac_address` - (Optional) Type: `string`. MAC address to be mapped to
* `mdix_enable` - (Optional) Type: `string`. RouterOS `mdix-enable`.
* `mtu` - (Optional) Type: `number`. RouterOS `mtu`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `noautoneg` - (Optional) Type: `string`. RouterOS `noautoneg`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling); use auto_negotiation instead. This attribute is read-only and ignored on write. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling); use auto_negotiation instead. This attribute is read-only and ignored on write.
* `orig_mac_address` - (Optional) Type: `string`. RouterOS `orig-mac-address`.
* `poe_out` - (Optional) Type: `string`. RouterOS `poe-out`.
* `poe_priority` - (Optional) Type: `number`. RouterOS `poe-priority`.
* `poe_voltage` - (Optional) Type: `string`. RouterOS `poe-voltage`.
* `power_cycle_interval` - (Optional) Type: `string`. RouterOS `power-cycle-interval`.
* `power_cycle_ping_enabled` - (Optional) Type: `bool`. RouterOS `power-cycle-ping-enabled`.
* `rate_select` - (Optional) Type: `string`. RouterOS `sfp-rate-select`.
* `rx_flow_control` - (Optional) Type: `string`. RouterOS `rx-flow-control`.
* `sfp_ignore_rx_los` - (Optional) Type: `string`. RouterOS `sfp-ignore-rx-los`.
* `sfp_rate_select` - (Optional) Type: `string`. RouterOS `sfp-rate-select`.
* `sfp_shutdown_temperature` - (Optional) Type: `number`. RouterOS `sfp-shutdown-temperature`.
* `speed` - (Optional) Type: `string`. RouterOS `speed`.
* `tx_flow_control` - (Optional) Type: `string`. RouterOS `tx-flow-control`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `advertising` - (Read-only) Type: `string`. RouterOS `advertising`.
* `autoneg` - (Read-only) Type: `bool`. RouterOS `autoneg`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling); use auto_negotiation instead. This attribute is read-only and ignored on write. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling); use auto_negotiation instead. This attribute is read-only and ignored on write.
* `blink` - (Read-only) Type: `string`. RouterOS `blink`.
* `cable_assembly_link_length` - (Read-only) Type: `string`. RouterOS `cable-assembly-link-length`.
* `cable_settings` - (Read-only) Type: `string`. RouterOS `cable-settings`.
* `cable_test` - (Read-only) Type: `string`. RouterOS `cable-test`.
* `cmis_module_state` - (Read-only) Type: `string`. RouterOS `cmis-module-state`.
* `cmis_revision` - (Read-only) Type: `string`. RouterOS `cmis-revision`.
* `combo` - (Read-only) Type: `number`. RouterOS `combo`.
* `connector_type` - (Read-only) Type: `string`. RouterOS `connector-type`.
* `copper_active_om4_link_length` - (Read-only) Type: `number`. RouterOS `copper-active-om4-link-length`.
* `default_name` - (Read-only) Type: `string`. RouterOS `default-name`.
* `disable_time` - (Read-only) Type: `string`. RouterOS `disable-time`.
* `encoding` - (Read-only) Type: `string`. RouterOS `encoding`.
* `extrastats` - (Read-only) Type: `string`. RouterOS `extrastats`.
* `fec` - (Read-only) Type: `number`. RouterOS `fec`.
* `flowcntrl` - (Read-only) Type: `string`. RouterOS `flowcntrl`.
* `flowcontrol` - (Read-only) Type: `number`. RouterOS `flowcontrol`.
* `full_duplex` - (Read-only) Type: `string`. RouterOS `full-duplex`.
* `hastxqueuestats` - (Read-only) Type: `bool`. RouterOS `hastxqueuestats`.
* `link_partner_advertising` - (Read-only) Type: `string`. RouterOS `link-partner-advertising`.
* `loop_protect_status` - (Read-only) Type: `string`. RouterOS `loop-protect-status`.
* `manufacturing_date` - (Read-only) Type: `string`. RouterOS `manufacturing-date`.
* `max_l2_mtu` - (Read-only) Type: `number`. RouterOS `max-l2-mtu`.
* `max_power` - (Read-only) Type: `string`. RouterOS `max-power`.
* `module_present` - (Read-only) Type: `bool`. RouterOS `module-present`.
* `non_mgmt` - (Read-only) Type: `string`. RouterOS `non-mgmt`.
* `om1_link_length` - (Read-only) Type: `number`. RouterOS `om1-link-length`.
* `om2_link_length` - (Read-only) Type: `number`. RouterOS `om2-link-length`.
* `om3_link_length` - (Read-only) Type: `number`. RouterOS `om3-link-length`.
* `om4_link_length` - (Read-only) Type: `number`. RouterOS `om4-link-length`.
* `om5_link_length` - (Read-only) Type: `number`. RouterOS `om5-link-length`.
* `passthrough_interface` - (Read-only) Type: `string`. RouterOS `passthrough-interface`.
* `pcie_passthrough` - (Read-only) Type: `number`. RouterOS `pcie-passthrough`.
* `poe` - (Read-only) Type: `string`. RouterOS `poe`.
* `poe_out_current` - (Read-only) Type: `number`. RouterOS `poe-out-current`.
* `poe_out_power` - (Read-only) Type: `string`. RouterOS `poe-out-power`.
* `poe_out_status` - (Read-only) Type: `string`. RouterOS `poe-out-status`.
* `poe_out_voltage` - (Read-only) Type: `string`. RouterOS `poe-out-voltage`.
* `poe_v` - (Read-only) Type: `bool`. RouterOS `poe-v`.
* `poecurr` - (Read-only) Type: `number`. RouterOS `poecurr`.
* `poeping` - (Read-only) Type: `string`. RouterOS `poeping`.
* `poepower` - (Read-only) Type: `number`. RouterOS `poepower`.
* `poevolt` - (Read-only) Type: `number`. RouterOS `poevolt`.
* `power_class` - (Read-only) Type: `number`. RouterOS `power-class`.
* `power_cycle` - (Read-only) Type: `string`. RouterOS `power-cycle`.
* `power_cycle_after` - (Read-only) Type: `string`. RouterOS `power-cycle-after`.
* `power_cycle_host_alive` - (Read-only) Type: `bool`. RouterOS `power-cycle-host-alive`.
* `power_cycle_ping_address` - (Read-only) Type: `string`. RouterOS `power-cycle-ping-address`.
* `power_cycle_ping_timeout` - (Read-only) Type: `string`. RouterOS `power-cycle-ping-timeout`.
* `qstats` - (Read-only) Type: `string`. RouterOS `qstats`.
* `rate` - (Read-only) Type: `string`. RouterOS `rate`.
* `reset_counters` - (Read-only) Type: `string`. RouterOS `reset-counters`.
* `reset_mac_address` - (Read-only) Type: `string`. RouterOS `reset-mac-address`.
* `running` - (Read-only) Type: `bool`. RouterOS `running`.
* `rx_align_error` - (Read-only) Type: `string`. RouterOS `rx-align-error`.
* `rx_broadcast` - (Read-only) Type: `number`. RouterOS `rx-broadcast`.
* `rx_bytes` - (Read-only) Type: `number`. RouterOS `rx-bytes`.
* `rx_carrier_error` - (Read-only) Type: `string`. RouterOS `rx-carrier-error`.
* `rx_code_error` - (Read-only) Type: `string`. RouterOS `rx-code-error`.
* `rx_control` - (Read-only) Type: `string`. RouterOS `rx-control`.
* `rx_drop` - (Read-only) Type: `string`. RouterOS `rx-drop`.
* `rx_error_events` - (Read-only) Type: `string`. RouterOS `rx-error-events`.
* `rx_fcs_error` - (Read-only) Type: `string`. RouterOS `rx-fcs-error`.
* `rx_fragment` - (Read-only) Type: `string`. RouterOS `rx-fragment`.
* `rx_jabber` - (Read-only) Type: `string`. RouterOS `rx-jabber`.
* `rx_length_error` - (Read-only) Type: `string`. RouterOS `rx-length-error`.
* `rx_loss` - (Read-only) Type: `bool`. RouterOS `rx-loss`.
* `rx_multicast` - (Read-only) Type: `number`. RouterOS `rx-multicast`.
* `rx_overflow` - (Read-only) Type: `string`. RouterOS `rx-overflow`.
* `rx_packet` - (Read-only) Type: `number`. RouterOS `rx-packet`.
* `rx_pause` - (Read-only) Type: `string`. RouterOS `rx-pause`.
* `rx_power` - (Read-only) Type: `string`. RouterOS `rx-power`.
* `rx_too_long` - (Read-only) Type: `string`. RouterOS `rx-too-long`.
* `rx_too_short` - (Read-only) Type: `string`. RouterOS `rx-too-short`.
* `rx_unicast` - (Read-only) Type: `string`. RouterOS `rx-unicast`.
* `rx_unknown_op` - (Read-only) Type: `string`. RouterOS `rx-unknown-op`.
* `send_interval` - (Read-only) Type: `string`. RouterOS `send-interval`.
* `sfp` - (Read-only) Type: `bool`. RouterOS `sfp`.
* `sfp_supported` - (Read-only) Type: `string`. RouterOS `sfp-supported`.
* `sfprate` - (Read-only) Type: `number`. RouterOS `sfprate`.
* `sfpshutdown` - (Read-only) Type: `bool`. RouterOS `sfpshutdown`.
* `sm_link_length` - (Read-only) Type: `string`. RouterOS `sm-link-length`.
* `status` - (Read-only) Type: `string`. RouterOS `status`.
* `supply_voltage` - (Read-only) Type: `string`. RouterOS `supply-voltage`.
* `supported` - (Read-only) Type: `string`. RouterOS `supported`.
* `temperature` - (Read-only) Type: `string`. RouterOS `temperature`.
* `tx_bias_current` - (Read-only) Type: `number`. RouterOS `tx-bias-current`.
* `tx_broadcast` - (Read-only) Type: `number`. RouterOS `tx-broadcast`.
* `tx_bytes` - (Read-only) Type: `number`. RouterOS `tx-bytes`.
* `tx_collision` - (Read-only) Type: `string`. RouterOS `tx-collision`.
* `tx_control` - (Read-only) Type: `string`. RouterOS `tx-control`.
* `tx_deferred` - (Read-only) Type: `string`. RouterOS `tx-deferred`.
* `tx_drop` - (Read-only) Type: `string`. RouterOS `tx-drop`.
* `tx_excessive_collision` - (Read-only) Type: `string`. RouterOS `tx-excessive-collision`.
* `tx_excessive_deferred` - (Read-only) Type: `string`. RouterOS `tx-excessive-deferred`.
* `tx_fault` - (Read-only) Type: `bool`. RouterOS `tx-fault`.
* `tx_fcs_error` - (Read-only) Type: `string`. RouterOS `tx-fcs-error`.
* `tx_fragment` - (Read-only) Type: `string`. RouterOS `tx-fragment`.
* `tx_jabber` - (Read-only) Type: `string`. RouterOS `tx-jabber`.
* `tx_late_collision` - (Read-only) Type: `string`. RouterOS `tx-late-collision`.
* `tx_multicast` - (Read-only) Type: `number`. RouterOS `tx-multicast`.
* `tx_multiple_collision` - (Read-only) Type: `string`. RouterOS `tx-multiple-collision`.
* `tx_packet` - (Read-only) Type: `number`. RouterOS `tx-packet`.
* `tx_pause` - (Read-only) Type: `string`. RouterOS `tx-pause`.
* `tx_pause_honorred` - (Read-only) Type: `string`. RouterOS `tx-pause-honorred`.
* `tx_power` - (Read-only) Type: `string`. RouterOS `tx-power`.
* `tx_rx_1024_1518` - (Read-only) Type: `string`. RouterOS `tx-rx-1024-1518`.
* `tx_rx_1024_max` - (Read-only) Type: `string`. RouterOS `tx-rx-1024-max`.
* `tx_rx_128_255` - (Read-only) Type: `string`. RouterOS `tx-rx-128-255`.
* `tx_rx_1519_max` - (Read-only) Type: `string`. RouterOS `tx-rx-1519-max`.
* `tx_rx_256_511` - (Read-only) Type: `string`. RouterOS `tx-rx-256-511`.
* `tx_rx_512_1023` - (Read-only) Type: `string`. RouterOS `tx-rx-512-1023`.
* `tx_rx_64` - (Read-only) Type: `string`. RouterOS `tx-rx-64`.
* `tx_rx_65_127` - (Read-only) Type: `string`. RouterOS `tx-rx-65-127`.
* `tx_rx_bytes` - (Read-only) Type: `string`. RouterOS `tx-rx-bytes`.
* `tx_rx_packets` - (Read-only) Type: `string`. RouterOS `tx-rx-packets`.
* `tx_single_collision` - (Read-only) Type: `string`. RouterOS `tx-single-collision`.
* `tx_too_short` - (Read-only) Type: `string`. RouterOS `tx-too-short`.
* `tx_total_collision` - (Read-only) Type: `string`. RouterOS `tx-total-collision`.
* `tx_underrun` - (Read-only) Type: `string`. RouterOS `tx-underrun`.
* `tx_unicast` - (Read-only) Type: `string`. RouterOS `tx-unicast`.
* `vendor_name` - (Read-only) Type: `string`. RouterOS `vendor-name`.
* `vendor_part_number` - (Read-only) Type: `string`. RouterOS `vendor-part-number`.
* `vendor_revision` - (Read-only) Type: `string`. RouterOS `vendor-revision`.
* `vendor_serial` - (Read-only) Type: `string`. RouterOS `vendor-serial`.
* `wavelength` - (Read-only) Type: `string`. RouterOS `wavelength`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_ethernet.example '*3'

# Named router
terraform import routeros_interface_ethernet.example 'home/*3'

# By name
terraform import routeros_interface_ethernet.example 'home/my-resource-name'
```
