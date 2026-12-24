---
subcategory: "Interfaces"
page_title: "RouterOS: routeros_interface_gre"
description: |-
  Manages the RouterOS `/interface/gre` menu.
---

# Resource: routeros_interface_gre

Manages the RouterOS `/interface/gre` menu.

## Example Usage

```terraform
resource "routeros_interface_gre" "gre_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # allow_fast_path = true
  # clamp_tcp_mss = true
  # dont_fragment = "no"
  # dscp = "inherit"
  # ipsec_secret = "REDACTED"
  # keepalive = "1"
  # local_address = "10.99.0.1"
  # mtu = 0
  # name = "tf-example"
  # remote_address = "10.99.0.1"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `allow_fast_path` - (Optional) Type: `bool`. Whether to allow FastPath processing. Must be disabled if IPsec tunneling is used.
* `clamp_tcp_mss` - (Optional) Type: `bool`. Controls whether to change MSS size for received TCP SYN packets. When enabled, a router will change the MSS size for received TCP SYN packets if the current MSS size exceeds the tunnel interface MTU (taking into account the TCP/IP overhead). The received encapsulated packet will still contain the original MSS, and only after decapsulation the MSS is changed.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disabled` - (Optional) Type: `bool`. Whether the entry is disabled.
* `dont_fragment` - (Optional) Type: `string`. Whether to include DF bit in related packets: no   - fragment if needed,   inherit   - use Dont Fragment flag of original packet. (Without Dont Fragment: inherit - packet may be fragmented).
* `dscp` - (Optional) Type: `string`. Set dscp value in Gre header to a fixed value or inherit from dscp value taken from tunnelled traffic
* `ipsec_secret` - (Optional, Sensitive) Type: `string`. When secret is specified, router adds dynamic IPsec peer to remote-address with pre-shared key and policy (by default phase2 uses sha1/aes128cbc).
* `keepalive` - (Optional) Type: `string`. Tunnel keepalive parameter sets the time interval in which the tunnel running flag will remain even if the remote end of tunnel goes down. If configured time,retries fail, interface running flag is removed. Parameters are written in following format: KeepaliveInterval,KeepaliveRetries where KeepaliveInterval is time interval and KeepaliveRetries - number of retry attempts. By default keepalive is set to 10 seconds and 10 retries.
* `local_address` - (Optional) Type: `string`. IP address that will be used for local tunnel end. If set to 0.0.0.0 then IP address of outgoing interface will be used.
* `mtu` - (Optional) Type: `string`. Layer3 Maximum transmission unit. A number, or `auto`.
* `name` - (Optional) Type: `string`. Name of the tunnel.
* `remote_address` - (Optional) Type: `string`. IP address of remote tunnel end.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `actual_mtu` - (Read-only) Type: `number`. RouterOS `actual-mtu`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_interface_gre.example '*3'

# Named router
terraform import routeros_interface_gre.example 'home/*3'

# By name
terraform import routeros_interface_gre.example 'home/my-resource-name'
```
