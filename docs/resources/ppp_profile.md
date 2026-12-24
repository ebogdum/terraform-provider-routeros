---
subcategory: "PPP"
page_title: "RouterOS: routeros_ppp_profile"
description: |-
  Manages the RouterOS `/ppp/profile` menu.
---

# Resource: routeros_ppp_profile

Manages the RouterOS `/ppp/profile` menu.

## Example Usage

```terraform
resource "routeros_ppp_profile" "profile_example" {
  # router = "my-router"  # which router to target; omit for the default
  name = "tf-example"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # address_list = "replace-me"
  # bridge = "bridge1"
  # bridge_horizon = "replace-me"
  # bridge_learning = "no"
  # bridge_path_cost = "replace-me"
  # bridge_port_priority = "replace-me"
  # bridge_port_trusted = "replace-me"
  # bridge_port_vid = "replace-me"
  # change_tcp_mss = "no"
  # dhcpv6_lease_time = "replace-me"
  # dhcpv6_pd_pool = "replace-me"
  # dhcpv6_use_radius = "replace-me"
  # dns_server = "1.1.1.1,8.8.8.8"
  # idle_timeout = "replace-me"
  # incoming_filter = "replace-me"
  # insert_queue_before = "replace-me"
  # interface_list = "replace-me"
  # local_address = "10.99.0.1"
  # on_down = "replace-me"
  # on_up = "replace-me"
  # only_one = "no"
  # outgoing_filter = "replace-me"
  # parent_queue = "replace-me"
  # remote_address = "10.99.0.1"
  # remote_ipv6_prefix_pool = "replace-me"
  # remote_ipv6_prefix_reuse = "replace-me"
  # session_timeout = "replace-me"
  # use_compression = "no"
  # use_encryption = "no"
  # use_ipv6 = "yes"
  # use_mpls = "no"
  # use_upnp = "replace-me"
  # wins_server = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address_list` - (Optional) Type: `string`. RouterOS `address-list`.
* `bridge` - (Optional) Type: `string`. RouterOS `bridge`.
* `bridge_horizon` - (Optional) Type: `string`. RouterOS `bridge-horizon`.
* `bridge_learning` - (Optional) Type: `string`. RouterOS `bridge-learning`.
* `bridge_path_cost` - (Optional) Type: `string`. RouterOS `bridge-path-cost`.
* `bridge_port_priority` - (Optional) Type: `string`. RouterOS `bridge-port-priority`.
* `bridge_port_trusted` - (Optional) Type: `string`. RouterOS `bridge-port-trusted`.
* `bridge_port_vid` - (Optional) Type: `string`. RouterOS `bridge-port-vid`.
* `change_tcp_mss` - (Optional) Type: `string`. RouterOS `change-tcp-mss`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `dhcpv6_lease_time` - (Optional) Type: `string`. RouterOS `dhcpv6-lease-time`.
* `dhcpv6_pd_pool` - (Optional) Type: `string`. RouterOS `dhcpv6-pd-pool`.
* `dhcpv6_use_radius` - (Optional) Type: `string`. RouterOS `dhcpv6-use-radius`.
* `dns_server` - (Optional) Type: `string`. RouterOS `dns-server`.
* `idle_timeout` - (Optional) Type: `string`. RouterOS `idle-timeout`.
* `incoming_filter` - (Optional) Type: `string`. RouterOS `incoming-filter`.
* `insert_queue_before` - (Optional) Type: `string`. RouterOS `insert-queue-before`.
* `interface_list` - (Optional) Type: `string`. RouterOS `interface-list`.
* `local_address` - (Optional) Type: `string`. RouterOS `local-address`.
* `name` - (Required) Type: `string`. RouterOS `name`.
* `on_down` - (Optional) Type: `string`. RouterOS `on-down`.
* `on_up` - (Optional) Type: `string`. RouterOS `on-up`.
* `only_one` - (Optional) Type: `string`. RouterOS `only-one`.
* `outgoing_filter` - (Optional) Type: `string`. RouterOS `outgoing-filter`.
* `parent_queue` - (Optional) Type: `string`. RouterOS `parent-queue`.
* `queue_type` - (Optional) Type: `string`. RouterOS `queue-type`.
* `rate_limit` - (Optional) Type: `string`. RouterOS `rate-limit`.
* `remote_address` - (Optional) Type: `string`. RouterOS `remote-address`.
* `remote_ipv6_prefix_pool` - (Optional) Type: `string`. RouterOS `remote-ipv6-prefix-pool`.
* `remote_ipv6_prefix_reuse` - (Optional) Type: `string`. RouterOS `remote-ipv6-prefix-reuse`.
* `session_timeout` - (Optional) Type: `string`. RouterOS `session-timeout`.
* `use_compression` - (Optional) Type: `string`. RouterOS `use-compression`.
* `use_encryption` - (Optional) Type: `string`. RouterOS `use-encryption`.
* `use_ipv6` - (Optional) Type: `string`. RouterOS `use-ipv6`.
* `use_mpls` - (Optional) Type: `string`. RouterOS `use-mpls`.
* `use_upnp` - (Optional) Type: `string`. RouterOS `use-upnp`.
* `wins_server` - (Optional) Type: `string`. RouterOS `wins-server`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `def` - (Read-only) Type: `string`. RouterOS `def`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `default`); RouterOS rejects it. Read-only and ignored on write - use `default`. **Deprecated.** Not a RouterOS REST property (WebFig-only spelling of `default`); RouterOS rejects it. Read-only and ignored on write - use `default`.
* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `ipv6` - (Read-only) Type: `string`. RouterOS `ipv6`.
* `queue_type_rx_tx` - (Read-only) Type: `string`. RouterOS `queue-type-rx-tx`.
* `rate_limit_rx_tx` - (Read-only) Type: `string`. RouterOS `rate-limit-rx-tx`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ppp_profile.example '*3'

# Named router
terraform import routeros_ppp_profile.example 'home/*3'

# By name
terraform import routeros_ppp_profile.example 'home/my-resource-name'
```
