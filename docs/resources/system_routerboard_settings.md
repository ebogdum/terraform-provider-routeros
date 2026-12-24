---
subcategory: "System"
page_title: "RouterOS: routeros_system_routerboard_settings"
description: |-
  Manages the RouterOS `/system/routerboard/settings` menu.
---

# Resource: routeros_system_routerboard_settings

Manages the RouterOS `/system/routerboard/settings` menu.

## Example Usage

```terraform
resource "routeros_system_routerboard_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # auto_upgrade = "replace-me"
  # boot_device = "replace-me"
  # boot_protocol = "replace-me"
  # cpu_frequency = "replace-me"
  # force_backup_booter = "replace-me"
  # preboot_etherboot = "replace-me"
  # preboot_etherboot_server = "replace-me"
  # protected_routerboot = "replace-me"
  # reformat_hold_button = "replace-me"
  # reformat_hold_button_max = "replace-me"
  # silent_boot = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `auto_upgrade` - (Optional) Type: `string`. RouterOS `auto-upgrade`.
* `baud_rate` - (Optional) Type: `string`. RouterOS `baud-rate`.
* `boot_delay` - (Optional) Type: `string`. RouterOS `boot-delay`.
* `boot_device` - (Optional) Type: `string`. RouterOS `boot-device`.
* `boot_os` - (Optional) Type: `string`. RouterOS `boot-os`.
* `boot_protocol` - (Optional) Type: `string`. RouterOS `boot-protocol`.
* `cpu_frequency` - (Optional) Type: `string`. RouterOS `cpu-frequency`.
* `disable_pci` - (Optional) Type: `string`. RouterOS `disable-pci`.
* `enable_jumper_reset` - (Optional) Type: `string`. RouterOS `enable-jumper-reset`.
* `enter_setup_on` - (Optional) Type: `string`. RouterOS `enter-setup-on`.
* `etherboot_port` - (Optional) Type: `string`. RouterOS `etherboot-port`.
* `force_backup_booter` - (Optional) Type: `string`. RouterOS `force-backup-booter`.
* `gpio_function` - (Optional) Type: `string`. RouterOS `gpio-function`.
* `init_delay` - (Optional) Type: `string`. RouterOS `init-delay`.
* `preboot_etherboot` - (Optional) Type: `string`. RouterOS `preboot-etherboot`.
* `preboot_etherboot_server` - (Optional) Type: `string`. RouterOS `preboot-etherboot-server`.
* `preferred_architecture` - (Optional) Type: `string`. RouterOS `preferred-architecture`.
* `protected_routerboot` - (Optional) Type: `string`. RouterOS `protected-routerboot`.
* `reformat_hold_button` - (Optional) Type: `string`. RouterOS `reformat-hold-button`.
* `reformat_hold_button_max` - (Optional) Type: `string`. RouterOS `reformat-hold-button-max`.
* `silent_boot` - (Optional) Type: `string`. RouterOS `silent-boot`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_system_routerboard_settings.this 'home'
```
