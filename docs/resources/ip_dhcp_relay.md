---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_relay"
description: |-
  Manages the RouterOS `/ip/dhcp-relay` menu.
---

# Resource: routeros_ip_dhcp_relay

Manages the RouterOS `/ip/dhcp-relay` menu.

## Example Usage

```terraform
resource "routeros_ip_dhcp_relay" "dhcp_relay_example" {
  # router = "my-router"  # which router to target; omit for the default
  dhcp_server = "127.0.0.1"
  interface = "ether1"
  name = "tf-example"

  disabled = false

  # Optional attributes (uncomment as needed):
  # add_relay_info = false
  # delay_threshold = "1h"
  # dhcp_server_vrf = "replace-me"
  # local_address = "10.99.0.1"
  # relay_info_remote_id = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `add_relay_info` - (Optional) Type: `bool`. RouterOS `add-relay-info`.
* `delay_threshold` - (Optional) Type: `string`. RouterOS `delay-threshold`.
* `dhcp_server` - (Required) Type: `string`. RouterOS `dhcp-server`.
* `dhcp_server_vrf` - (Optional) Type: `string`. RouterOS `dhcp-server-vrf`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `local_address` - (Optional) Type: `string`. RouterOS `local-address`.
* `local_address_as_src_ip` - (Optional) Type: `string`. RouterOS `local-address-as-src-ip`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `relay_info_remote_id` - (Optional) Type: `string`. RouterOS `relay-info-remote-id`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `local_address_as_source_ip` - (Read-only) Type: `bool`. RouterOS `local-address-as-source-ip`.
* `reset_counters` - (Read-only) Type: `string`. RouterOS `reset-counters`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_relay.example '*3'

# Named router
terraform import routeros_ip_dhcp_relay.example 'home/*3'

# By name
terraform import routeros_ip_dhcp_relay.example 'home/my-resource-name'
```
