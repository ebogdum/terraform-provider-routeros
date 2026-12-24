---
subcategory: "Routing"
page_title: "RouterOS: routeros_routing_igmp_proxy"
description: |-
  Manages the RouterOS `/routing/igmp-proxy` menu.
---

# Resource: routeros_routing_igmp_proxy

Manages the RouterOS `/routing/igmp-proxy` menu.

## Example Usage

```terraform
resource "routeros_routing_igmp_proxy" "igmp_proxy_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # query_interval = "1h"
  # query_response_interval = "1h"
  # quick_leave = false
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `query_interval` - (Optional) Type: `string`. RouterOS `query-interval`.
* `query_response_interval` - (Optional) Type: `string`. RouterOS `query-response-interval`.
* `quick_leave` - (Optional) Type: `bool`. RouterOS `quick-leave`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `id` - (Read-only) Type: `string`. Menu path, prefixed by the router name when `router` is set.

## Import

This menu exists once per router. Import it by router name:

```sh
terraform import routeros_routing_igmp_proxy.this 'home'
```
