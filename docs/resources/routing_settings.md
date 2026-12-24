---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_settings"
description: |-
  Manages the RouterOS `/routing/settings` menu.
---

# Resource: routeros_routing_settings

Manages the RouterOS `/routing/settings` menu.

## Example Usage

```terraform
resource "routeros_routing_settings" "settings_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # check_gateway_ping_count = 0
  # check_gateway_ping_interval = "1h"
  # check_gateway_ping_timeout = "1h"
  # policy_rules = []
  # single_process = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `check_gateway_ping_count` - (Optional) Type: `number`. RouterOS `check-gateway-ping-count`.
* `check_gateway_ping_interval` - (Optional) Type: `string`. RouterOS `check-gateway-ping-interval`.
* `check_gateway_ping_timeout` - (Optional) Type: `string`. RouterOS `check-gateway-ping-timeout`.
* `connected_in_chain` - (Optional) Type: `string`. RouterOS `connected-in-chain`.
* `dynamic_in_chain` - (Optional) Type: `string`. RouterOS `dynamic-in-chain`.
* `policy_rules` - (Optional) Type: `list`. RouterOS `policy-rules`.
* `single_process` - (Optional) Type: `bool`. RouterOS `single-process`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_routing_settings.this 'home'
```
