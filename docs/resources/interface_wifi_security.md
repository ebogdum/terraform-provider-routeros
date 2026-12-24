---
subcategory: "Wireless"
page_title: "RouterOS: routeros_interface_wifi_security"
description: |-
  Manages the RouterOS `/interface/wifi/security` menu.
---

# Resource: routeros_interface_wifi_security

Manages the RouterOS `/interface/wifi/security` menu.

## Example Usage

```terraform
resource "routeros_interface_wifi_security" "security_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment  = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # beacon_protection = "replace-me"
  # ciphers = "tkip"
  # connect_group = "replace-me"
  # connect_priority = "replace-me"
  # dh_groups = "replace-me"
  # disable_pmkid = "replace-me"
  # eap_accounting = "replace-me"
  # eap_anonymous_identity = "replace-me"
  # eap_certificate_mode = "replace-me"
  # eap_methods = "replace-me"
  # eap_password = "REDACTED"
  # eap_tls_certificate = "replace-me"
  # eap_username = "replace-me"
  # encryption = "replace-me"
  # ft_enabled = "replace-me"
  # ft_mobility_domain = "replace-me"
  # ft_nas_identifier = "replace-me"
  # ft_over_ds = "replace-me"
  # ft_preserve_vlan_id = "replace-me"
  # ft_r0_key_lifetime = "replace-me"
  # ft_reassoc_deadline = "replace-me"
  # group_encryption = "replace-me"
  # group_key_update = "replace-me"
  # management_encryption = "replace-me"
  # management_protection = "replace-me"
  # multi_passphrase_group = "replace-me"
  # owe_transition_interface = "replace-me"
  # passphrase = "replace-me"
  # sae_anti_clogging_threshold = "replace-me"
  # sae_max_failure_rate = "replace-me"
  # sae_pwe = "replace-me"
  # types = "wpa-psk"
  # wps = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `authentication_types` - (Optional) Type: `string`. RouterOS `authentication-types`.
* `beacon_protection` - (Optional) Type: `string`. RouterOS `beacon-protection`.
* `ciphers` - (Optional) Type: `string`. RouterOS `encryption`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `connect_group` - (Optional) Type: `string`. RouterOS `connect-group`.
* `connect_priority` - (Optional) Type: `string`. RouterOS `connect-priority`.
* `dh_groups` - (Optional) Type: `string`. RouterOS `dh-groups`.
* `disable_pmkid` - (Optional) Type: `string`. RouterOS `disable-pmkid`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `eap_accounting` - (Optional) Type: `string`. RouterOS `eap-accounting`.
* `eap_anonymous_identity` - (Optional) Type: `string`. RouterOS `eap-anonymous-identity`.
* `eap_certificate_mode` - (Optional) Type: `string`. RouterOS `eap-certificate-mode`.
* `eap_methods` - (Optional) Type: `string`. RouterOS `eap-methods`.
* `eap_password` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `eap_tls_certificate` - (Optional) Type: `string`. RouterOS `eap-tls-certificate`.
* `eap_username` - (Optional) Type: `string`. RouterOS `eap-username`.
* `encryption` - (Optional) Type: `string`. RouterOS `encryption`.
* `ft` - (Optional) Type: `string`. RouterOS `ft`.
* `ft_enabled` - (Optional) Type: `string`. RouterOS `ft`.
* `ft_mobility_domain` - (Optional) Type: `string`. RouterOS `ft-mobility-domain`.
* `ft_nas_identifier` - (Optional) Type: `string`. RouterOS `ft-nas-identifier`.
* `ft_over_ds` - (Optional) Type: `string`. RouterOS `ft-over-ds`.
* `ft_preserve_vlanid` - (Optional) Type: `string`. RouterOS `ft-preserve-vlanid`.
* `ft_r0_key_lifetime` - (Optional) Type: `string`. RouterOS `ft-r0-key-lifetime`.
* `ft_reassoc_deadline` - (Optional) Type: `string`. RouterOS `ft-reassociation-deadline`.
* `ft_reassociation_deadline` - (Optional) Type: `string`. RouterOS `ft-reassociation-deadline`.
* `group_encryption` - (Optional) Type: `string`. RouterOS `group-encryption`.
* `group_key_update` - (Optional) Type: `string`. RouterOS `group-key-update`.
* `management_encryption` - (Optional) Type: `string`. RouterOS `management-encryption`.
* `management_protection` - (Optional) Type: `string`. RouterOS `management-protection`.
* `multi_passphrase_group` - (Optional) Type: `string`. RouterOS `multi-passphrase-group`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `owe_transition_interface` - (Optional) Type: `string`. RouterOS `owe-transition-interface`.
* `passphrase` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `sae_anti_clogging_threshold` - (Optional) Type: `string`. RouterOS `sae-anti-clogging-threshold`.
* `sae_max_failure_rate` - (Optional) Type: `string`. RouterOS `sae-max-failure-rate`.
* `sae_pwe` - (Optional) Type: `string`. RouterOS `sae-pwe`.
* `types` - (Optional) Type: `string`. RouterOS `authentication-types`.
* `wps` - (Optional) Type: `string`. RouterOS `wps`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_wifi_security.example '*3'

# Named router
terraform import routeros_interface_wifi_security.example 'home/*3'

# By name
terraform import routeros_interface_wifi_security.example 'home/my-resource-name'
```
