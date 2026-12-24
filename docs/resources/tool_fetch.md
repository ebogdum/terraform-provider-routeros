---
subcategory: "Tools"
page_title: "RouterOS: routeros_tool_fetch"
description: |-
  Runs the RouterOS `/tool/fetch` command. Change `trigger` to run it again.
---

# Resource: routeros_tool_fetch

Runs the RouterOS `/tool/fetch` command. Change `trigger` to run it again.

## Example Usage

```terraform
resource "routeros_tool_fetch" "fetch_example" {
  # router = "my-router"  # which router to target; omit for the default
  url = "https://example.com"

  # Optional attributes (uncomment as needed):
  # mode = "http"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `mode` - (Optional) Type: `string`. Protocol to use, such as `https`.
* `params` - (Optional, Sensitive) Type: `map`. Parameters of the command, sent to RouterOS as they are. Keys with dots are allowed. Example: { ca = "my-ca", name = "new-cert" }.
* `target_id` - (Optional) Type: `string`. RouterOS `.id` of the row the command works on. Commands that work on one row need it.
* `trigger` - (Optional) Type: `string`. Change it to run the command again.
* `url` - (Required) Type: `string`. Address to fetch.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `output` - (Read-only, Sensitive) Type: `list`. Rows the command returned.
* `id` - (Read-only) Type: `string`. Random identifier of this run.
