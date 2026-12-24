---
subcategory: "DHCP"
page_title: "RouterOS: routeros_ip_dhcp_server_lease"
description: |-
  Manages the RouterOS `/ip/dhcp-server/lease` menu.
---

# Resource: routeros_ip_dhcp_server_lease

Manages the RouterOS `/ip/dhcp-server/lease` menu.

Needs an existing DHCP server.

## Example Usage

```terraform
resource "routeros_ip_dhcp_server_lease" "lease_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # address = "replace-me"
  # agent_circuit_id = "replace-me"
  # agent_remote_id = "replace-me"
  # allow_dual_stack_queue = "replace-me"
  # always_broadcast = false
  # block_access = false
  # client_id = "replace-me"
  # dhcp_option_set = "4.294967295e+09"
  # insert_queue_before = "replace-me"
  # lease_time = "1h"
  # mac_address = "10.99.0.0/24"
  # parent_queue = "replace-me"
  # queue_type = "replace-me"
  # rate_limit = "replace-me"
  # routes = "replace-me"
  # server = "replace-me"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `address` - (Optional) Type: `string`. RouterOS `address`.
* `address_lists` - (Optional) Type: `string`. RouterOS `address-lists`.
* `agent_circuit_id` - (Optional) Type: `string`. RouterOS `agent-circuit-id`.
* `agent_remote_id` - (Optional) Type: `string`. RouterOS `agent-remote-id`.
* `allow_dual_stack_queue` - (Optional) Type: `string`. RouterOS `allow-dual-stack-queue`.
* `always_broadcast` - (Optional) Type: `bool`. RouterOS `always-broadcast`.
* `block_access` - (Optional) Type: `bool`. RouterOS `block-access`.
* `client_id` - (Optional) Type: `string`. RouterOS `client-id`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `dhcp_option` - (Optional) Type: `string`. RouterOS `dhcp-option`.
* `dhcp_option_set` - (Optional) Type: `string`. RouterOS `dhcp-option-set`.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `insert_queue_before` - (Optional) Type: `string`. RouterOS `insert-queue-before`.
* `lease_time` - (Optional) Type: `string`. RouterOS `lease-time`.
* `mac_address` - (Optional) Type: `string`. RouterOS `mac-address`.
* `parent_queue` - (Optional) Type: `string`. RouterOS `parent-queue`.
* `queue_type` - (Optional) Type: `string`. RouterOS `queue-type`.
* `rate_limit` - (Optional) Type: `string`. RouterOS `rate-limit`.
* `routes` - (Optional) Type: `string`. RouterOS `routes`.
* `server` - (Optional) Type: `string`. RouterOS `server`.
* `use_src_mac` - (Optional) Type: `string`. RouterOS `use-src-mac`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `active_address` - (Read-only) Type: `string`. RouterOS `active-address`.
* `active_agent_circuit_id` - (Read-only) Type: `string`. RouterOS `active-agent-circuit-id`.
* `active_agent_remote_id` - (Read-only) Type: `string`. RouterOS `active-agent-remote-id`.
* `active_class_id` - (Read-only) Type: `string`. RouterOS `active-class-id`.
* `active_client_id` - (Read-only) Type: `string`. RouterOS `active-client-id`.
* `active_host_name` - (Read-only) Type: `string`. RouterOS `active-host-name`.
* `active_mac_address` - (Read-only) Type: `string`. RouterOS `active-mac-address`.
* `active_server` - (Read-only) Type: `string`. RouterOS `active-server`.
* `address_list` - (Read-only) Type: `string`. RouterOS `address-list`.
* `age` - (Read-only) Type: `string`. RouterOS `age`.
* `blocked` - (Read-only) Type: `bool`. RouterOS `blocked`.
* `bridge_port` - (Read-only) Type: `string`. RouterOS `bridge-port`.
* `check_status` - (Read-only) Type: `string`. RouterOS `check-status`.
* `dhcp_options` - (Read-only) Type: `string`. RouterOS `dhcp-options`.
* `dyn` - (Read-only) Type: `string`. RouterOS `dyn`.
* `dynamic` - (Read-only) Type: `bool`. RouterOS `dynamic`.
* `expires_after` - (Read-only) Type: `string`. RouterOS `expires-after`.
* `last_seen` - (Read-only) Type: `string`. RouterOS `last-seen`.
* `last_sent_counter` - (Read-only) Type: `string`. RouterOS `last-sent-counter`.
* `make_static` - (Read-only) Type: `string`. RouterOS `make-static`.
* `ping` - (Read-only) Type: `string`. RouterOS `ping`.
* `radius` - (Read-only) Type: `bool`. RouterOS `radius`.
* `reconfigure_key` - (Read-only, Sensitive) Type: `string`. RouterOS `reconfigure-key`.
* `reconfigure_status` - (Read-only) Type: `string`. RouterOS `reconfigure-status`.
* `rostat` - (Read-only) Type: `string`. RouterOS `rostat`.
* `send_reconfigure` - (Read-only) Type: `string`. RouterOS `send-reconfigure`.
* `src_mac_address` - (Read-only) Type: `string`. RouterOS `src-mac-address`.
* `stat` - (Read-only) Type: `string`. RouterOS `stat`.
* `use_src_mac_address` - (Read-only) Type: `bool`. RouterOS `use-src-mac-address`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_ip_dhcp_server_lease.example '*3'

# Named router
terraform import routeros_ip_dhcp_server_lease.example 'home/*3'
```
