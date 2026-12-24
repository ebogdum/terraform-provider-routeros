---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_server"
description: |-
  Manages the RouterOS `/ip/dhcp-server` menu.
---

# Resource: routeros_ip_dhcp_server

Manages the RouterOS `/ip/dhcp-server` menu.

## Example Usage

```terraform
resource "routeros_ip_dhcp_server" "dhcp_server_example" {
  # router = "my-router"  # which router to target; omit for the default
  interface = "ether1"
  name = "tf-example"

  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address_pool = "replace-me"
  # allow_dual_stack_queue = true
  # always_broadcast = false
  # authoritative = "yes"
  # bootp_lease_time = "4.294967295e+09"
  # bootp_support = "static"
  # client_mac_limit = 0
  # conflict_detection = true
  # delay_threshold = "1h"
  # dhcp_option_set = "4.294967295e+09"
  # dynamic_lease_identifiers = "mac-address"
  # insert_queue_before = "0"
  # lease_script = "replace-me"
  # lease_time = "1800"
  # parent_queue = "replace-me"
  # relay = "10.99.0.1"
  # server_address = "10.99.0.0/24"
  # use_framed_as_classless = true
  # use_radius = "no"
  # use_reconfigure = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `add_arp` - (Optional) Type: `string`. RouterOS `add-arp`.
* `add_dns_entries` - (Optional) Type: `string`. RouterOS `add-dns-entries`.
* `add_dns_entries_suffix` - (Optional) Type: `string`. RouterOS `add-dns-entries-suffix`.
* `address_lists` - (Optional) Type: `string`. RouterOS `address-lists`.
* `address_pool` - (Optional) Type: `string`. RouterOS `address-pool`.
* `allow_dual_stack_queue` - (Optional) Type: `bool`. RouterOS `allow-dual-stack-queue`.
* `always_broadcast` - (Optional) Type: `bool`. RouterOS `always-broadcast`.
* `authoritative` - (Optional) Type: `string`. RouterOS `authoritative`.
* `bootp_lease_time` - (Optional) Type: `string`. RouterOS `bootp-lease-time`.
* `bootp_support` - (Optional) Type: `string`. RouterOS `bootp-support`.
* `client_mac_limit` - (Optional) Type: `string`. A number, or `unlimited`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `conflict_detection` - (Optional) Type: `bool`. RouterOS `conflict-detection`.
* `delay_threshold` - (Optional) Type: `string`. RouterOS `delay-threshold`.
* `dhcp_option_set` - (Optional) Type: `string`. RouterOS `dhcp-option-set`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dynamic_lease_identifiers` - (Optional) Type: `string`. RouterOS `dynamic-lease-identifiers`.
* `insert_queue_before` - (Optional) Type: `string`. RouterOS `insert-queue-before`.
* `interface` - (Required) Type: `string`. RouterOS `interface`.
* `lease_script` - (Optional) Type: `string`. RouterOS `lease-script`.
* `lease_time` - (Optional) Type: `string`. RouterOS `lease-time`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `parent_queue` - (Optional) Type: `string`. RouterOS `parent-queue`.
* `relay` - (Optional) Type: `string`. RouterOS `relay`.
* `server_address` - (Optional) Type: `string`. RouterOS `server-address`.
* `support_broadband_tr101` - (Optional) Type: `string`. RouterOS `support-broadband-tr101`.
* `use_framed_as_classless` - (Optional) Type: `bool`. RouterOS `use-framed-as-classless`.
* `use_radius` - (Optional) Type: `string`. RouterOS `use-radius`.
* `use_reconfigure` - (Optional) Type: `bool`. RouterOS `use-reconfigure`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `add_arp_for_leases` - (Read-only) Type: `bool`. RouterOS `add-arp-for-leases`.
* `address_list` - (Read-only) Type: `string`. RouterOS `address-list`.
* `dynbootp` - (Read-only) Type: `string`. RouterOS `dynbootp`.
* `invalid` - (Read-only) Type: `bool`. RouterOS `invalid`.
* `support_the_broadband_forum_tr_101` - (Read-only) Type: `bool`. RouterOS `support-the-broadband-forum-tr-101`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_server.example '*3'

# Named router
terraform import routeros_ip_dhcp_server.example 'home/*3'

# By name
terraform import routeros_ip_dhcp_server.example 'home/my-resource-name'
```
