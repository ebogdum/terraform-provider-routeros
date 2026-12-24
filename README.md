# Terraform Provider for MikroTik RouterOS 7

[![Terraform Registry](https://img.shields.io/badge/terraform-registry-7B42BC?logo=terraform&logoColor=white)](https://registry.terraform.io/providers/ebogdum/routeros/latest)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/ebogdum/terraform-provider-routeros.svg)](https://pkg.go.dev/github.com/ebogdum/terraform-provider-routeros)

I built this provider to manage MikroTik **RouterOS 7.x** devices as code with
Terraform. It has **320 resources, 286 data sources and 75 actions**, all over
the RouterOS REST API.

You can manage one router or a whole fleet from a single configuration, keep
firewall rules in a fixed order, import what is already on a device, and see and
correct changes made outside Terraform.

> **Keywords:** terraform-provider-mikrotik, terraform-provider-routeros,
> mikrotik terraform, routeros terraform, mikrotik infrastructure as code,
> routeros REST API, mikrotik automation, network as code, mikrotik CHR,
> mikrotik fleet management, terraform firewall mikrotik, mikrotik IPsec
> terraform.

## Table of contents

- [Why this provider](#why-this-provider)
- [Quick start](#quick-start)
- [Multi-router fleet management](#multi-router-fleet-management)
- [Coverage](#coverage)
- [Safety guards](#safety-guards)
- [Drift detection and reconciliation](#drift-detection-and-reconciliation)
- [Resources, data sources, and actions](#resources-data-sources-and-actions)
- [Authentication and TLS](#authentication-and-tls)
- [Development](#development)
- [Release process](#release-process)
- [Upgrading](#upgrading)
- [Release history](#release-history)
- [License](#license)

## Why this provider

| Feature | What you get |
|---|---|
| RouterOS API | REST (HTTPS) |
| Resources / data sources / actions | 320 / 286 / 75 |
| Multi-router from one provider block | Yes (named map, no provider aliases) |
| Firewall ordering | Yes (`routeros_rule_order` fixes the order of new and existing rules) |
| RouterOS versions | Names that changed between versions or boards are translated for the router in use |
| Lockout safety guards | Firewall, users, user groups, services, watchdog, MAC server |
| Secrets | Hidden in plan output; write-only password for `routeros_user` |
| Out-of-band drift detection | Yes, including properties removed on the router |
| Terraform import | Yes (`<router>/<.id>` format) |
| Plugin framework | terraform-plugin-framework (v1.19.0) |
| Minimum Terraform | 1.4 |
| Minimum RouterOS | 7.1 (REST API requirement) |

## Quick start

```hcl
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
  insecure = true # set to false in production with a real cert
}

resource "routeros_ip_address" "lan" {
  address   = "192.168.88.1/24"
  interface = "bridge1"
  comment   = "Managed by Terraform"
}

resource "routeros_ip_firewall_filter" "allow_established" {
  chain            = "input"
  action           = "accept"
  connection_state = "established,related"
  comment          = "Managed by Terraform"
}
```

Run `terraform init`, then `terraform apply`.

### Install for local development

```sh
# 1. Build the provider binary
make build

# 2. Tell Terraform to use the local binary instead of the registry
cat > ~/.terraformrc <<EOF
provider_installation {
  dev_overrides {
    "ebogdum/routeros" = "$(pwd)/bin"
  }
  direct {}
}
EOF
```

## Multi-router fleet management

Manage every router in your network from a single Terraform configuration.
No provider aliases, no duplicate blocks - just a named map.

```hcl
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
    edge_nw = {
      host     = "https://10.0.2.1"
      username = "admin"
      password = var.edge_nw_password
      insecure = true
    }
  }
}

# Push the same identity policy to every router with one resource.
resource "routeros_system_identity" "label" {
  for_each = toset(["core", "edge_se", "edge_nw"])
  router   = each.key
  name     = each.key
}

# Cross-router data flow: feed core's address-list into edge_se's firewall.
data "routeros_ip_firewall_address_list" "core_lan" {
  router = "core"
}

resource "routeros_ip_firewall_filter" "edge_to_core" {
  router           = "edge_se"
  chain            = "forward"
  action           = "accept"
  src_address_list = data.routeros_ip_firewall_address_list.core_lan.records[0].list
  comment          = "Allow core LAN inbound"
}
```

Omit `router =` to target the default - the entry named `default`, or the
first router in sorted order if there is no `default`.

## Coverage

Menus covered include:

- **IP**: address, route, pool, ARP, DHCP server/client/relay, DNS, firewall
  (filter, NAT, mangle, raw, address-list, layer7-protocol, service-port),
  IPsec (incl. policy-group, QKD keys), hotspot (incl. service-port), proxy,
  service, neighbor (incl. discovery-settings), kid-control, traffic-flow
  (incl. IPFIX), media, cloud (incl. advanced), DNS (static, forwarders,
  adlist), settings.
- **IPv6**: address, route, pool, DHCP client/server/relay (incl. relay
  options), firewall family, neighbor discovery (incl. default prefix),
  settings.
- **Interface**: bridge (port, vlan, msti, mst-config, settings, filter, nat,
  calea, host), bonding, vlan, vrrp, wireguard (peers), wifi (wave2 +
  legacy), 6to4, eoip, eoipv6, gre, gre6, ipip, ipipv6, l2tp client/server,
  list (members), macsec, macvlan, ovpn client/server, ppp, pppoe, pptp,
  sstp, veth, vrrp, vti.
- **Routing**: BGP (connection, template), OSPF (instance, area,
  interface-template, static-neighbor), RIP (instance, interface, neighbor),
  ISIS (instance, interface-template), filter (rule, select-rule, chain),
  BFD, RPKI (session), IGMP-Proxy, PIM-SM, table, rule.
- **System**: identity, clock, NTP client/server, scheduler, script,
  package (incl. local-update mirror), resource (incl. IRQ affinity, USB
  settings), health settings, routerboard (settings and the mode/WPS/reset
  button bindings), backup, logging (action), users (user, group, ssh-keys,
  aaa), notes, history, watchdog, leds.
- **Tools**: bandwidth-test, netwatch, fetch, sniffer, traffic-generator
  (with packet templates), email, sms, romon, mac-server, snmp-get,
  snmp-walk.
- **Certificate**: full lifecycle (sign, export, import, SCEP, ACME, CRL).
- **Queue**: simple, tree, type, interface.
- **SNMP**: community, send-trap.
- **Container**, **LCD**, **IoT/LoRa**, **disk**, **environment**, **RADIUS**.

Most resources have a data source of the same name for reading existing rows.

## Safety guards

I added guards for changes that would cut off your access to the router. They
refuse the change with an error. If you mean it, set `lockout_ack = true` on that
resource.

| Resource | What it refuses |
|---|---|
| `routeros_ip_firewall_filter`, `routeros_ipv6_firewall_filter`, `routeros_interface_bridge_filter` | A drop, reject or tarpit rule on `input` or `forward` that matches everything |
| `routeros_ip_firewall_raw`, `routeros_ipv6_firewall_raw` | A `prerouting` drop rule that matches everything |
| `routeros_ip_firewall_nat`, `routeros_ipv6_firewall_nat` | A `dstnat` redirect that matches everything |
| `routeros_ip_service` | Disabling the last management service |
| `routeros_user` | Deleting, disabling or demoting the last enabled administrator, or the account the provider signs in with |
| `routeros_user_group` | Taking a sign-in or write permission away from the `full` group |
| `routeros_tool_mac_server` | Emptying `allowed-interface-list`, which ends MAC-Winbox recovery |
| `routeros_system_watchdog` | Settings that make the router reboot itself |

A guard looks at one rule at a time. It cannot tell whether a rule that has a
condition still matches your own session.

## Secrets

Passwords, keys and tokens are marked sensitive, so Terraform hides them in plan
output. **They are still plain text in the state file.** Encrypt the state
backend and restrict who can read it. For `routeros_user`, `password_wo` with
`password_wo_version` keeps the password out of plan and state (Terraform 1.11
or later).

## Drift detection and reconciliation

Every plan reads the router. If something was changed, added or removed outside
Terraform, the plan shows it and the next apply puts it back.

An attribute you remove from the configuration is cleared on the router when
RouterOS is able to unset it. Otherwise the router keeps its value.

## Resources, data sources, and actions

### Resources

A menu with rows (`/ip/address`, `/ip/firewall/filter`, ...) is a resource per
row. A settings menu (`/system/identity`, `/ip/dns`, ...) is one
resource per router.

### Data sources

Data sources query existing rows by property (`filter`) and return only the
columns you name (`proplist`).

```hcl
data "routeros_ip_address" "wan_ips" {
  filter = {
    interface = "ether1"
  }
}

output "wan_ip" {
  value = data.routeros_ip_address.wan_ips.records[0].address
}
```

### Actions

Actions run RouterOS commands (`/system/reboot`, `/log/info`,
`/tool/fetch`, `/certificate/sign`, `/file/read`, etc.). Change `trigger` to run one again. `params` and
`output` are sensitive.

```hcl
resource "routeros_log_info" "marker" {
  trigger = "v1"
  message = "Deployed by Terraform run ${terraform.workspace}"
}
```

## Authentication and TLS

Use HTTPS. There are three ways to connect:

| Mode | How |
|---|---|
| **HTTP** | `host = "http://..."` (the password crosses the network unencrypted) |
| **HTTPS with self-signed cert** | `host = "https://..."` + `insecure = true` |
| **HTTPS with verified cert** | `host = "https://..."` + `ca_cert = file("ca.pem")` |

For a single router you can use environment variables instead:

| Env var | Equivalent attribute |
|---|---|
| `ROUTEROS_HOST` | `host` |
| `ROUTEROS_USER` | `username` |
| `ROUTEROS_PASSWORD` | `password` |
| `ROUTEROS_CA_CERT` | `ca_cert` |
| `ROUTEROS_INSECURE` | `insecure` |
| `ROUTEROS_VERSION` | `ros_version` |

They are ignored when the provider block has a `routers` map and no `host`.

`timeout` (seconds, default 90) and `max_retries` (default 3) apply to all
routers. `ros_version` overrides the version the router reports.

## Development

Requires Go 1.26+ (see [go.mod](go.mod)) and Terraform 1.4+.

```sh
make build              # local provider binary
make test               # unit tests
make testacc            # acceptance -- WRITES TO THE ROUTER; requires ROUTEROS_HOST/USER/PASSWORD
make testacc-destructive # also reboots and resets it
make release-snapshot   # goreleaser dry-run (no publish, no sign)
make release            # signed release (requires GPG_FINGERPRINT)
make vet                # go vet (with and without the acceptance build tag)
```

Layout:

```
internal/client/         REST client, multi-router registry, type coercion, retry
                         classification, ordered-move support.
internal/schemautil/     Validators, plan modifiers, lockout guards.
internal/provider/       Provider entrypoint, resources, data sources, actions, tests.
docs/                    Terraform Registry markdown.
examples/                One .tf snippet per resource and data source.
```

`make test` runs every resource through create, plan, update, drift, import and
destroy against an in-process fake router. It needs no hardware.

## Release process

I tag the commit and run the release on my own machine:

```sh
git tag -s v1.2.3 -m 'release v1.2.3'
git push origin v1.2.3
make release
```

`make release` builds the archives, signs the checksum file with the key in
`GPG_FINGERPRINT` and creates the GitHub release. The Terraform Registry picks up
the published release.

Every pull request runs `vet`, the tests, a build and a vulnerability scan.

## Upgrading

v5.0.0 has breaking changes. Read the Breaking section of the
[changelog](CHANGELOG.md) before you upgrade.

In v2.0.0 I renamed and retyped attributes that could not have worked on v1. See
the [v2 upgrade guide](docs/guides/upgrading-to-v2.md) for the edits needed.

## Release history

See [CHANGELOG.md](CHANGELOG.md).

## License

MIT - see [LICENSE](LICENSE).
