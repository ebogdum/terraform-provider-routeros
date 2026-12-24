---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_client"
description: |-
  Manages the RouterOS `/ip/dhcp-client` menu.
---

# Resource: routeros_ip_dhcp_client

Manages the RouterOS `/ip/dhcp-client` menu.

An interface can have one client. The default configuration often has one already; import it instead of adding a second.

## Example Usage

```terraform
resource "routeros_ip_dhcp_client" "dhcp_client_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # add_default_route = "yes"
  # allow_reconfigure = false
  # check_gateway = "none"
  # default_route_distance = 0
  # default_route_tables = "replace-me"
  # dhcp_options = []
  # dscp = 0
  # interface = "ether1"
  # name = "tf-example"
  # script = "replace-me"
  # use_broadcast = "both"
  # use_peer_dns = true
  # use_peer_ntp = true
  # vlan_priority = 0
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `add_default_route` - (Optional) Type: `string`. RouterOS `add-default-route`.
* `allow_reconfigure` - (Optional) Type: `bool`. RouterOS `allow-reconfigure`.
* `check_gateway` - (Optional) Type: `string`. RouterOS `check-gateway`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `default_route_distance` - (Optional) Type: `number`. RouterOS `default-route-distance`.
* `default_route_tables` - (Optional) Type: `string`. RouterOS `default-route-tables`.
* `dhcp_options` - (Optional) Type: `set`. RouterOS `dhcp-options`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dscp` - (Optional) Type: `number`. RouterOS `dscp`.
* `interface` - (Optional) Type: `string`. RouterOS `interface`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `script` - (Optional) Type: `string`. RouterOS `script`.
* `use_broadcast` - (Optional) Type: `string`. RouterOS `use-broadcast`.
* `use_peer_dns` - (Optional) Type: `bool`. RouterOS `use-peer-dns`.
* `use_peer_ntp` - (Optional) Type: `bool`. RouterOS `use-peer-ntp`.
* `vlan_priority` - (Optional) Type: `number`. RouterOS `vlan-priority`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `address` - (Read-only) Type: `string`. RouterOS `address`.
* `allow_reconfigure_messages` - (Read-only) Type: `bool`. RouterOS `allow-reconfigure-messages`.
* `caps_managers` - (Read-only) Type: `string`. RouterOS `caps-managers`.
* `dhcp_server` - (Read-only) Type: `string`. RouterOS `dhcp-server`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `expires_after` - (Read-only) Type: `string`. RouterOS `expires-after`.
* `gateway` - (Read-only) Type: `string`. RouterOS `gateway`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `ip_address` - (Read-only) Type: `string`. RouterOS `ip-address`.
* `last_received_counter` - (Read-only) Type: `string`. RouterOS `last-received-counter`.
* `primary_dns` - (Read-only) Type: `string`. RouterOS `primary-dns`.
* `primary_ntp` - (Read-only) Type: `string`. RouterOS `primary-ntp`.
* `reconfigure_key` - (Read-only, Sensitive) Type: `string`. RouterOS `reconfigure-key`.
* `release` - (Read-only) Type: `string`. RouterOS `release`.
* `renew` - (Read-only) Type: `string`. RouterOS `renew`.
* `route` - (Read-only) Type: `string`. RouterOS `route`.
* `routing_tables` - (Read-only) Type: `string`. RouterOS `routing-tables`.
* `secondary_dns` - (Read-only) Type: `string`. RouterOS `secondary-dns`.
* `secondary_ntp` - (Read-only) Type: `string`. RouterOS `secondary-ntp`.
* `status` - (Read-only) Type: `string`. RouterOS `status`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_client.example '*3'

# Named router
terraform import routeros_ip_dhcp_client.example 'home/*3'

# By name
terraform import routeros_ip_dhcp_client.example 'home/my-resource-name'
```
