---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_server_network"
description: |-
  Manages the RouterOS `/ip/dhcp-server/network` menu.
---

# Resource: routeros_ip_dhcp_server_network

Manages the RouterOS `/ip/dhcp-server/network` menu.

## Example Usage

```terraform
resource "routeros_ip_dhcp_server_network" "network_example" {
  # router = "my-router"  # which router to target; omit for the default
  address = "10.255.255.0/30"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # boot_file_name = "replace-me"
  # caps_manager = "replace-me"
  # dhcp_option = "replace-me"
  # dhcp_option_set = "4.294967295e+09"
  # dns_server = "1.1.1.1,8.8.8.8"
  # domain = "example.local"
  # gateway = "10.255.255.1"
  # netmask = "255.255.255.0"
  # next_server = "replace-me"
  # ntp_server = "pool.ntp.org"
  # wins_server = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Required) Type: `string`. RouterOS `address`.
* `boot_file_name` - (Optional) Type: `string`. RouterOS `boot-file-name`.
* `caps_manager` - (Optional) Type: `string`. RouterOS `caps-manager`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `dhcp_option` - (Optional) Type: `string`. RouterOS `dhcp-option`.
* `dhcp_option_set` - (Optional) Type: `string`. RouterOS `dhcp-option-set`.
* `dns_none` - (Optional) Type: `string`. RouterOS `dns-none`.
* `dns_server` - (Optional) Type: `string`. RouterOS `dns-server`.
* `domain` - (Optional) Type: `string`. RouterOS `domain`.
* `gateway` - (Optional) Type: `string`. RouterOS `gateway`.
* `netmask` - (Optional) Type: `string`. RouterOS `netmask`.
* `next_server` - (Optional) Type: `string`. RouterOS `next-server`.
* `ntp_none` - (Optional) Type: `string`. RouterOS `ntp-none`.
* `ntp_server` - (Optional) Type: `string`. RouterOS `ntp-server`.
* `wins_server` - (Optional) Type: `string`. RouterOS `wins-server`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `caps_managers` - (Read-only) Type: `string`. RouterOS `caps-managers`.
* `dhcp_options` - (Read-only) Type: `string`. RouterOS `dhcp-options`.
* `dns_servers` - (Read-only) Type: `string`. RouterOS `dns-servers`.
* `dynamic` - (Read-only) Type: `string`. RouterOS `dynamic`.
* `nndns` - (Read-only) Type: `string`. RouterOS `nndns`.
* `nnntp` - (Read-only) Type: `string`. RouterOS `nnntp`.
* `no_dns` - (Read-only) Type: `bool`. RouterOS `no-dns`.
* `no_ntp` - (Read-only) Type: `bool`. RouterOS `no-ntp`.
* `ntp_servers` - (Read-only) Type: `string`. RouterOS `ntp-servers`.
* `wins_servers` - (Read-only) Type: `string`. RouterOS `wins-servers`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_server_network.example '*3'

# Named router
terraform import routeros_ip_dhcp_server_network.example 'home/*3'
```
