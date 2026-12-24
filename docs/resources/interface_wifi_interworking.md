---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_interworking"
description: |-
  Manages the RouterOS `/interface/wifi/interworking` menu.
---

# Resource: routeros_interface_wifi_interworking

Manages the RouterOS `/interface/wifi/interworking` menu.

## Example Usage

```terraform
resource "routeros_interface_wifi_interworking" "interworking_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # x3gpp_info = "replace-me"
  # x3gpp_info_raw = "replace-me"
  # authentication_types = "replace-me"
  # connection_capabilities = "replace-me"
  # dgaf = "replace-me"
  # domain_names = "replace-me"
  # esr = "replace-me"
  # hessid = "replace-me"
  # hotspot_2_0 = "replace-me"
  # internet = "replace-me"
  # ipv4_availability = "replace-me"
  # ipv6_availability = "replace-me"
  # network_type = "replace-me"
  # operational_classes = "replace-me"
  # operator_names = "replace-me"
  # realms = "replace-me"
  # realms_raw = "replace-me"
  # roaming_ois = "replace-me"
  # uesa = "replace-me"
  # venue = "replace-me"
  # venue_names = "replace-me"
  # wan_at_capacity = "replace-me"
  # wan_downlink = "replace-me"
  # wan_downlink_load = "replace-me"
  # wan_measurement_duration = "replace-me"
  # wan_status = "replace-me"
  # wan_symmetric = "replace-me"
  # wan_uplink = "replace-me"
  # wan_uplink_load = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `authentication_types` - (Optional) Type: `string`. RouterOS `authentication-types`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `connection_capabilities` - (Optional) Type: `string`. RouterOS `connection-capabilities`.
* `dgaf` - (Optional) Type: `string`. RouterOS `hotspot20-dgaf`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `domain_names` - (Optional) Type: `string`. RouterOS `domain-names`.
* `esr` - (Optional) Type: `string`. RouterOS `esr`.
* `hessid` - (Optional) Type: `string`. RouterOS `hessid`.
* `hotspot20` - (Optional) Type: `string`. RouterOS `hotspot20`.
* `hotspot20_dgaf` - (Optional) Type: `string`. RouterOS `hotspot20-dgaf`.
* `internet` - (Optional) Type: `string`. RouterOS `internet`.
* `ipv4_availability` - (Optional) Type: `string`. RouterOS `ipv4-availability`.
* `ipv6_availability` - (Optional) Type: `string`. RouterOS `ipv6-availability`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `network_type` - (Optional) Type: `string`. RouterOS `network-type`.
* `operational_classes` - (Optional) Type: `string`. RouterOS `operational-classes`.
* `operator_names` - (Optional) Type: `string`. RouterOS `operator-names`.
* `realms` - (Optional) Type: `string`. RouterOS `realms`.
* `realms_raw` - (Optional) Type: `string`. RouterOS `realms-raw`.
* `roaming_ois` - (Optional) Type: `string`. RouterOS `roaming-ois`.
* `uesa` - (Optional) Type: `string`. RouterOS `uesa`.
* `venue` - (Optional) Type: `string`. RouterOS `venue`.
* `venue_names` - (Optional) Type: `string`. RouterOS `venue-names`.
* `wan_at_capacity` - (Optional) Type: `string`. RouterOS `wan-at-capacity`.
* `wan_downlink` - (Optional) Type: `string`. RouterOS `wan-downlink`.
* `wan_downlink_load` - (Optional) Type: `string`. RouterOS `wan-downlink-load`.
* `wan_measurement_duration` - (Optional) Type: `string`. RouterOS `wan-measurement-duration`.
* `wan_status` - (Optional) Type: `string`. RouterOS `wan-status`.
* `wan_symmetric` - (Optional) Type: `string`. RouterOS `wan-symmetric`.
* `wan_uplink` - (Optional) Type: `string`. RouterOS `wan-uplink`.
* `wan_uplink_load` - (Optional) Type: `string`. RouterOS `wan-uplink-load`.
* `x3gpp_info` - (Optional) Type: `string`. RouterOS `3gpp-info`.
* `x3gpp_info_raw` - (Optional) Type: `string`. RouterOS `3gpp-info-raw`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wifi_interworking.example '*3'

# Named router
terraform import routeros_interface_wifi_interworking.example 'home/*3'

# By name
terraform import routeros_interface_wifi_interworking.example 'home/my-resource-name'
```
