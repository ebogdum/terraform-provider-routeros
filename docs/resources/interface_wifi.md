---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi"
description: |-
  Manages the RouterOS `/interface/wifi` menu.
---

# Resource: routeros_interface_wifi

Manages the RouterOS `/interface/wifi` menu.

A virtual interface needs exactly one of `radio_mac` and `master_interface`.

## Example Usage

```terraform
resource "routeros_interface_wifi" "wifi_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment  = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # x3gpp_info = "replace-me"
  # x3gpp_info_raw = "replace-me"
  # aaa = "replace-me"
  # antenna_gain = "replace-me"
  # arp = "replace-me"
  # arp_timeout = "replace-me"
  # authentication_types = "replace-me"
  # band = "replace-me"
  # beacon_interval = "replace-me"
  # beacon_protection = "replace-me"
  # bridge = "bridge1"
  # bridge_cost = "replace-me"
  # bridge_horizon = "replace-me"
  # called_format = "replace-me"
  # calling_format = "replace-me"
  # chains = "replace-me"
  # channel = "replace-me"
  # channel_width = "replace-me"
  # ciphers = "tkip"
  # client_isolation = "replace-me"
  # configuration = "replace-me"
  # connect_group = "replace-me"
  # connect_priority = "replace-me"
  # connection_capabilities = "replace-me"
  # country = "replace-me"
  # datapath = "replace-me"
  # deprioritize_unii_3_4 = "replace-me"
  # dgaf = "replace-me"
  # dh_groups = "replace-me"
  # disable_pmkid = "replace-me"
  # distance = "replace-me"
  # domain_names = "replace-me"
  # dtim_period = "replace-me"
  # eap_accounting = "replace-me"
  # eap_anonymous_identity = "replace-me"
  # eap_certificate_mode = "replace-me"
  # eap_methods = "replace-me"
  # eap_password = "REDACTED"
  # eap_tls_certificate = "replace-me"
  # eap_username = "replace-me"
  # esr = "replace-me"
  # frequency = "replace-me"
  # ft_enabled = "replace-me"
  # ft_mobility_domain = "replace-me"
  # ft_nas_identifier = "replace-me"
  # ft_over_ds = "replace-me"
  # ft_preserve_vlan_id = "replace-me"
  # ft_r0_key_lifetime = "replace-me"
  # ft_reassoc_deadline = "replace-me"
  # group_encryption = "replace-me"
  # group_key_update = "replace-me"
  # hessid = "replace-me"
  # hide_ssid = "replace-me"
  # hotspot_2_0 = "replace-me"
  # hw_protection_mode = "replace-me"
  # installation = "replace-me"
  # interface_list = "replace-me"
  # interim_update = "replace-me"
  # internet = "replace-me"
  # interworking = "replace-me"
  # ipv4_availability = "replace-me"
  # ipv6_availability = "replace-me"
  # l2mtu = "replace-me"
  # mac_address = "10.99.0.0/24"
  # mac_caching = "replace-me"
  # management_encryption = "replace-me"
  # management_protection = "replace-me"
  # manager = "replace-me"
  # max_clients = "replace-me"
  # max_tx_power = "replace-me"
  # mld_interface = "replace-me"
  # mld_name = "replace-me"
  # mode = "ap"
  # mtu = "replace-me"
  # multi_passphrase_group = "replace-me"
  # multicast_enhance = "replace-me"
  # name = "tf-example"
  # nas_identifier = "replace-me"
  # neighbor_group = "replace-me"
  # network_type = "replace-me"
  # operational_classes = "replace-me"
  # operator_names = "replace-me"
  # owe_transition_interface = "replace-me"
  # passphrase = "replace-me"
  # password_format = "replace-me"
  # qo_s_classifier = "replace-me"
  # realms = "replace-me"
  # realms_raw = "replace-me"
  # reselect_interval = "replace-me"
  # reselect_time = "replace-me"
  # roaming_ois = "replace-me"
  # rrm = "replace-me"
  # sae_anti_clogging_threshold = "replace-me"
  # sae_max_failure_rate = "replace-me"
  # sae_pwe = "replace-me"
  # secondary_frequency = "replace-me"
  # security = "replace-me"
  # skip_dfs_channels = "replace-me"
  # ssid = "replace-me"
  # station_roaming = "replace-me"
  # steering = "replace-me"
  # traffic_processing = "replace-me"
  # transition_request_count = "replace-me"
  # transition_threshold = "replace-me"
  # transition_threshold_period = "replace-me"
  # transition_threshold_time = "replace-me"
  # transition_time = "replace-me"
  # tx_chains = "replace-me"
  # types = "wpa-psk"
  # uesa = "replace-me"
  # username_format = "replace-me"
  # venue = "replace-me"
  # venue_names = "replace-me"
  # vlan_id = "replace-me"
  # wan_at_capacity = "replace-me"
  # wan_downlink = "replace-me"
  # wan_downlink_load = "replace-me"
  # wan_measurement_duration = "replace-me"
  # wan_status = "replace-me"
  # wan_symmetric = "replace-me"
  # wan_uplink = "replace-me"
  # wan_uplink_load = "replace-me"
  # wnm = "replace-me"
  # wps = "replace-me"
}
```

## Sub-object properties

RouterOS exposes this menu's sub-objects under **dotted** REST names -
`configuration.ssid`, `security.passphrase`, `channel.band` and so on. The
provider keeps them as flat Terraform attributes (`ssid`, `passphrase`, `band`)
and maps each one to its dotted wire name for you, so configuration written
against these attributes now reaches the device.

The section names themselves (`configuration`, `security`, `datapath`,
`channel`, `aaa`, `steering`) are separate top-level properties that reference a
named profile. Setting `configuration = "cfg-mb2"` selects a profile; setting
`ssid = "mb2"` writes an inline `configuration.ssid` override on the interface.
Prefer one style or the other per interface.

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `aaa` - (Optional) Type: `string`. RouterOS `aaa`.
* `antenna_gain` - (Optional) Type: `string`. RouterOS `configuration.antenna-gain`.
* `arp` - (Optional) Type: `string`. RouterOS `arp`.
* `arp_timeout` - (Optional) Type: `string`. RouterOS `arp-timeout`.
* `authentication_types` - (Optional) Type: `string`. RouterOS `security.authentication-types`.
* `band` - (Optional) Type: `string`. RouterOS `channel.band`.
* `beacon_interval` - (Optional) Type: `string`. RouterOS `configuration.beacon-interval`.
* `beacon_protection` - (Optional) Type: `string`. RouterOS `security.beacon-protection`.
* `bridge` - (Optional) Type: `string`. RouterOS `datapath.bridge`.
* `bridge_cost` - (Optional) Type: `string`. RouterOS `datapath.bridge-cost`.
* `bridge_horizon` - (Optional) Type: `string`. RouterOS `datapath.bridge-horizon`.
* `called_format` - (Optional) Type: `string`. RouterOS `aaa.called-format`.
* `calling_format` - (Optional) Type: `string`. RouterOS `aaa.calling-format`.
* `chains` - (Optional) Type: `string`. RouterOS `configuration.chains`.
* `channel` - (Optional) Type: `string`. RouterOS `channel`.
* `channel_width` - (Optional) Type: `string`. RouterOS `channel.width`.
* `ciphers` - (Optional) Type: `string`. RouterOS `security.encryption`.
* `client_isolation` - (Optional) Type: `string`. RouterOS `datapath.client-isolation`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `configuration` - (Optional) Type: `string`. RouterOS `configuration`.
* `connect_group` - (Optional) Type: `string`. RouterOS `security.connect-group`.
* `connect_priority` - (Optional) Type: `string`. RouterOS `security.connect-priority`.
* `connection_capabilities` - (Optional) Type: `string`. RouterOS `interworking.connection-capabilities`.
* `country` - (Optional) Type: `string`. RouterOS `configuration.country`.
* `datapath` - (Optional) Type: `string`. RouterOS `datapath`.
* `deprioritize_unii_3_4` - (Optional) Type: `string`. RouterOS `channel.deprioritize-unii-3-4`.
* `dgaf` - (Optional) Type: `string`. RouterOS `interworking.hotspot20-dgaf`.
* `dh_groups` - (Optional) Type: `string`. RouterOS `security.dh-groups`.
* `disable_pmkid` - (Optional) Type: `string`. RouterOS `security.disable-pmkid`.
* `disable_running_check` - (Optional) Type: `string`. RouterOS `disable-running-check`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `distance` - (Optional) Type: `string`. RouterOS `configuration.distance`.
* `domain_names` - (Optional) Type: `string`. RouterOS `interworking.domain-names`.
* `dtim_period` - (Optional) Type: `string`. RouterOS `configuration.dtim-period`.
* `eap_accounting` - (Optional) Type: `string`. RouterOS `security.eap-accounting`.
* `eap_anonymous_identity` - (Optional) Type: `string`. RouterOS `security.eap-anonymous-identity`.
* `eap_certificate_mode` - (Optional) Type: `string`. RouterOS `security.eap-certificate-mode`.
* `eap_methods` - (Optional) Type: `string`. RouterOS `security.eap-methods`.
* `eap_password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `eap_tls_certificate` - (Optional) Type: `string`. RouterOS `security.eap-tls-certificate`.
* `eap_username` - (Optional) Type: `string`. RouterOS `security.eap-username`.
* `esr` - (Optional) Type: `string`. RouterOS `interworking.esr`.
* `frequency` - (Optional) Type: `string`. RouterOS `channel.frequency`.
* `ft_enabled` - (Optional) Type: `string`. RouterOS `security.ft`.
* `ft_mobility_domain` - (Optional) Type: `string`. RouterOS `security.ft-mobility-domain`.
* `ft_nas_identifier` - (Optional) Type: `string`. RouterOS `security.ft-nas-identifier`.
* `ft_over_ds` - (Optional) Type: `string`. RouterOS `security.ft-over-ds`.
* `ft_r0_key_lifetime` - (Optional) Type: `string`. RouterOS `security.ft-r0-key-lifetime`.
* `ft_reassoc_deadline` - (Optional) Type: `string`. RouterOS `security.ft-reassociation-deadline`.
* `group_encryption` - (Optional) Type: `string`. RouterOS `security.group-encryption`.
* `group_key_update` - (Optional) Type: `string`. RouterOS `security.group-key-update`.
* `hessid` - (Optional) Type: `string`. RouterOS `interworking.hessid`.
* `hide_ssid` - (Optional) Type: `string`. RouterOS `configuration.hide-ssid`.
* `hotspot_2_0` - (Optional) Type: `string`. RouterOS `interworking.hotspot20`.
* `hw_protection_mode` - (Optional) Type: `string`. RouterOS `configuration.hw-protection-mode`.
* `installation` - (Optional) Type: `string`. RouterOS `configuration.installation`.
* `interface_list` - (Optional) Type: `string`. RouterOS `datapath.interface-list`.
* `interim_update` - (Optional) Type: `string`. RouterOS `aaa.interim-update`.
* `internet` - (Optional) Type: `string`. RouterOS `interworking.internet`.
* `interworking` - (Optional) Type: `string`. RouterOS `interworking`.
* `ipv4_availability` - (Optional) Type: `string`. RouterOS `interworking.ipv4-availability`.
* `ipv6_availability` - (Optional) Type: `string`. RouterOS `interworking.ipv6-availability`.
* `l2mtu` - (Optional) Type: `string`. RouterOS `l2mtu`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `mac_caching` - (Optional) Type: `string`. RouterOS `aaa.mac-caching`.
* `management_encryption` - (Optional) Type: `string`. RouterOS `security.management-encryption`.
* `management_protection` - (Optional) Type: `string`. RouterOS `security.management-protection`.
* `manager` - (Optional) Type: `string`. RouterOS `configuration.manager`.
* `master_interface` - (Optional) Type: `string`. RouterOS `master-interface`.
* `max_clients` - (Optional) Type: `string`. RouterOS `configuration.max-clients`.
* `max_tx_power` - (Optional) Type: `string`. RouterOS `configuration.tx-power`.
* `mld_interface` - (Optional) Type: `string`. RouterOS `mld-interface`.
* `mld_name` - (Optional) Type: `string`. RouterOS `mld-name`.
* `mode` - (Optional) Type: `string`. RouterOS `configuration.mode`.
* `mtu` - (Optional) Type: `string`. RouterOS `mtu`.
* `multi_passphrase_group` - (Optional) Type: `string`. RouterOS `security.multi-passphrase-group`.
* `multicast_enhance` - (Optional) Type: `string`. RouterOS `configuration.multicast-enhance`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `nas_identifier` - (Optional) Type: `string`. RouterOS `aaa.nas-identifier`.
* `neighbor_group` - (Optional) Type: `string`. RouterOS `steering.neighbor-group`.
* `network_type` - (Optional) Type: `string`. RouterOS `interworking.network-type`.
* `operational_classes` - (Optional) Type: `string`. RouterOS `interworking.operational-classes`.
* `operator_names` - (Optional) Type: `string`. RouterOS `interworking.operator-names`.
* `owe_transition_interface` - (Optional) Type: `string`. RouterOS `security.owe-transition-interface`.
* `passphrase` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `password_format` - (Optional) Type: `string`. RouterOS `aaa.password-format`.
* `radio_mac` - (Optional) Type: `string`. RouterOS `radio-mac`.
* `realms` - (Optional) Type: `string`. RouterOS `interworking.realms`.
* `realms_raw` - (Optional) Type: `string`. RouterOS `interworking.realms-raw`.
* `reselect_interval` - (Optional) Type: `string`. RouterOS `channel.reselect-interval`.
* `reselect_time` - (Optional) Type: `string`. RouterOS `channel.reselect-time`.
* `roaming_ois` - (Optional) Type: `string`. RouterOS `interworking.roaming-ois`.
* `rrm` - (Optional) Type: `string`. RouterOS `steering.rrm`.
* `sae_anti_clogging_threshold` - (Optional) Type: `string`. RouterOS `security.sae-anti-clogging-threshold`.
* `sae_max_failure_rate` - (Optional) Type: `string`. RouterOS `security.sae-max-failure-rate`.
* `sae_pwe` - (Optional) Type: `string`. RouterOS `security.sae-pwe`.
* `secondary_frequency` - (Optional) Type: `string`. RouterOS `channel.secondary-frequency`.
* `security` - (Optional) Type: `string`. RouterOS `security`.
* `skip_dfs_channels` - (Optional) Type: `string`. RouterOS `channel.skip-dfs-channels`.
* `ssid` - (Optional) Type: `string`. RouterOS `configuration.ssid`.
* `station_roaming` - (Optional) Type: `string`. RouterOS `configuration.station-roaming`.
* `steering` - (Optional) Type: `string`. RouterOS `steering`.
* `traffic_processing` - (Optional) Type: `string`. RouterOS `datapath.traffic-processing`.
* `transition_request_count` - (Optional) Type: `string`. RouterOS `steering.transition-request-count`.
* `transition_threshold` - (Optional) Type: `string`. RouterOS `steering.transition-threshold`.
* `transition_threshold_period` - (Optional) Type: `string`. RouterOS `steering.transition-request-period`.
* `transition_threshold_time` - (Optional) Type: `string`. RouterOS `steering.transition-threshold-time`.
* `transition_time` - (Optional) Type: `string`. RouterOS `steering.transition-time`.
* `tx_chains` - (Optional) Type: `string`. RouterOS `configuration.tx-chains`.
* `types` - (Optional) Type: `string`. RouterOS `security.authentication-types`.
* `uesa` - (Optional) Type: `string`. RouterOS `interworking.uesa`.
* `username_format` - (Optional) Type: `string`. RouterOS `aaa.username-format`.
* `venue` - (Optional) Type: `string`. RouterOS `interworking.venue`.
* `venue_names` - (Optional) Type: `string`. RouterOS `interworking.venue-names`.
* `vlan_id` - (Optional) Type: `string`. RouterOS `datapath.vlan-id`.
* `wan_at_capacity` - (Optional) Type: `string`. RouterOS `interworking.wan-at-capacity`.
* `wan_downlink` - (Optional) Type: `string`. RouterOS `interworking.wan-downlink`.
* `wan_downlink_load` - (Optional) Type: `string`. RouterOS `interworking.wan-downlink-load`.
* `wan_measurement_duration` - (Optional) Type: `string`. RouterOS `interworking.wan-measurement-duration`.
* `wan_status` - (Optional) Type: `string`. RouterOS `interworking.wan-status`.
* `wan_symmetric` - (Optional) Type: `string`. RouterOS `interworking.wan-symmetric`.
* `wan_uplink` - (Optional) Type: `string`. RouterOS `interworking.wan-uplink`.
* `wan_uplink_load` - (Optional) Type: `string`. RouterOS `interworking.wan-uplink-load`.
* `wnm` - (Optional) Type: `string`. RouterOS `steering.wnm`.
* `wps` - (Optional) Type: `string`. RouterOS `security.wps`.
* `x3gpp_info` - (Optional) Type: `string`. RouterOS `interworking.3gpp-info`.
* `x3gpp_info_raw` - (Optional) Type: `string`. RouterOS `interworking.3gpp-info-raw`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `bound` - (Read-only) Type: `bool`. RouterOS `bound`.
* `cap` - (Read-only) Type: `string`. RouterOS `cap`.
* `capcond` - (Read-only) Type: `string`. RouterOS `capcond`.
* `channel_priorities` - (Read-only) Type: `string`. RouterOS `channel-priorities`.
* `current_channel` - (Read-only) Type: `string`. RouterOS `current-channel`.
* `flat_snoop` - (Read-only) Type: `string`. RouterOS `flat-snoop`.
* `freq_usage` - (Read-only) Type: `string`. RouterOS `freq-usage`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `master` - (Read-only) Type: `bool`. RouterOS `master`.
* `mldslv` - (Read-only) Type: `string`. RouterOS `mldslv`.
* `nonvirt` - (Read-only) Type: `string`. RouterOS `nonvirt`.
* `notmldmaster` - (Read-only) Type: `string`. RouterOS `notmldmaster`.
* `open_flow_switch` - (Read-only) Type: `string`. RouterOS `open-flow-switch`.
* `openflow` - (Read-only) Type: `string`. RouterOS `openflow`.
* `reset_mac_address` - (Read-only) Type: `string`. RouterOS `reset-mac-address`.
* `scan` - (Read-only) Type: `string`. RouterOS `scan`.
* `sniffer` - (Read-only) Type: `string`. RouterOS `sniffer`.
* `state` - (Read-only) Type: `string`. RouterOS `state`.
* `suppbands` - (Read-only) Type: `number`. RouterOS `suppbands`.
* `suppchans` - (Read-only) Type: `number`. RouterOS `suppchans`.
* `tx_power` - (Read-only) Type: `string`. RouterOS `configuration.tx-power`.
* `virt` - (Read-only) Type: `string`. RouterOS `virt`.
* `wps_accept` - (Read-only) Type: `string`. RouterOS `wps-accept`.
* `wps_client` - (Read-only) Type: `string`. RouterOS `wps-client`.
* `x2g_probe_delay` - (Read-only) Type: `string`. RouterOS `2g-probe-delay`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wifi.example '*3'

# Named router
terraform import routeros_interface_wifi.example 'home/*3'

# By name
terraform import routeros_interface_wifi.example 'home/my-resource-name'
```
