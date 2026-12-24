---
page_title: "Provider: RouterOS"
description: |-
  Manage MikroTik RouterOS 7.x devices with Terraform.
---

# RouterOS Provider

I built this provider to manage MikroTik RouterOS 7.x devices over their REST
API. It has 320 resources, 286 data sources and 75 actions.

One provider block can manage a single router or a whole fleet through a
named `routers` map. Every resource, data source and action takes an optional
`router` attribute, which you leave out to target the default.

## Before You Start

RouterOS is not one API. It is one per board and one per release. A property
that exists on a hAP ax³ running 7.23 can be missing on a CCR, read-only on a
CRS, or renamed in the next stable. I translate the renames I know of for the router in
use, and every write is first checked against the properties the router accepts. Whole menus for hardware you do not have
(CAPsMAN, wireless, LTE, UPS, SFP) are simply absent. MikroTik keeps moving things between
releases.

I cannot test every board and version, so expect the occasional rough edge on one
I do not have. It usually shows up
as a 400 from the device on apply, an attribute that never stops showing a
diff, or a value that reads back empty.

If you run into one, please open a pull request. The fix is usually a few lines
in that resource's schema, and a change that comes with the RouterOS version,
the board name and the exact error the device returned is most of the way
there already.

## Example Usage

```terraform
terraform {
  required_providers {
    routeros = {
      source  = "ebogdum/routeros"
      version = "~> 5.0"
    }
  }
}

provider "routeros" {
  host     = "https://192.0.2.1"
  username = "admin"
  password = var.routeros_password
  insecure = true
}

resource "routeros_ip_address" "lan" {
  address   = "192.168.88.1/24"
  interface = "bridge1"
  comment   = "LAN gateway"
}
```

## Multi-Router Fleet

```terraform
provider "routeros" {
  routers = {
    core = {
      host     = "https://10.0.0.1"
      username = "admin"
      password = var.core_password
      insecure = true
    }
    edge_se = {
      host     = "https://10.0.1.1"
      username = "admin"
      password = var.edge_se_password
      insecure = true
    }
  }
}

resource "routeros_system_identity" "label" {
  for_each = toset(["core", "edge_se"])
  router   = each.key
  name     = each.key
}

data "routeros_ip_route" "core_routes" {
  router = "core"
}
```

## Environment Variables

Single-router shorthand fields fall back to environment variables when not
set in the provider block:

| Variable | Provider attribute |
|---|---|
| `ROUTEROS_HOST` | `host` |
| `ROUTEROS_USER` | `username` |
| `ROUTEROS_PASSWORD` | `password` |
| `ROUTEROS_CA_CERT` | `ca_cert` |
| `ROUTEROS_INSECURE` | `insecure` |
| `ROUTEROS_VERSION` | `ros_version` |

They are ignored when the block has a `routers` map and no `host`.

`timeout` sets the seconds to wait for one request (default 90). `max_retries`
sets how often a failed request is repeated (default 3, 0 turns retries off).
Both apply to all routers.

## Safety Guards

I added guards for changes that would cut off your access to the router. They
refuse the change unless the resource sets `lockout_ack = true`:

- firewall filter, raw, NAT and bridge filter rules that match everything and
  drop or redirect it
- `routeros_ip_service` - disabling the last management service
- `routeros_user` - deleting, disabling or demoting the last administrator, or
  the account the provider signs in with
- `routeros_user_group` - taking a sign-in or write permission from the `full` group
- `routeros_tool_mac_server` - emptying `allowed-interface-list`
- `routeros_system_watchdog` - settings that make the router reboot itself

## Secrets

Passwords, keys and tokens are hidden in plan output. **They are still plain
text in the state file**, so encrypt the backend and restrict access to it.
`routeros_user` has `password_wo`, which is never stored.
