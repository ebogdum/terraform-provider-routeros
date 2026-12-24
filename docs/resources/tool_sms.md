---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_sms"
description: |-
  Manages the RouterOS `/tool/sms` menu.
---

# Resource: routeros_tool_sms

Manages the RouterOS `/tool/sms` menu.

## Example Usage

```terraform
resource "routeros_tool_sms" "sms_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # allowed_number = "replace-me"
  # channel = 0
  # polling = false
  # port = "443"
  # receive_enabled = false
  # remove_sent_sms_after_send = false
  # secret = "REDACTED"
  # sim_pin = "replace-me"
  # sms_storage = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allowed_number` - (Optional) Type: `string`. RouterOS `allowed-number`.
* `channel` - (Optional) Type: `number`. RouterOS `channel`.
* `polling` - (Optional) Type: `bool`. RouterOS `polling`.
* `port` - (Optional) Type: `string`. RouterOS `port`.
* `receive_enabled` - (Optional) Type: `bool`. RouterOS `receive-enabled`.
* `remove_sent_sms_after_send` - (Optional) Type: `bool`. RouterOS `remove-sent-sms-after-send`.
* `secret` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `sim_pin` - (Optional, Sensitive) Type: `string`. **Sensitive.**
* `sms_storage` - (Optional) Type: `string`. RouterOS `sms-storage`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `last_ussd` - (Read-only) Type: `string`. RouterOS `last-ussd`.
* `status` - (Read-only) Type: `string`. RouterOS `status`.
* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_tool_sms.this 'home'
```
