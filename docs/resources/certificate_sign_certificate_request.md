---
subcategory: "Certificates"
page_title: "RouterOS: routeros_certificate_sign_certificate_request"
description: |-
  Runs the RouterOS `/certificate/sign-certificate-request` command. Change `trigger` to run it again.
---

# Resource: routeros_certificate_sign_certificate_request

Runs the RouterOS `/certificate/sign-certificate-request` command. Change `trigger` to run it again.

Set `target_id` to the `.id` of the CA certificate.

## Example Usage

```terraform
resource "routeros_certificate_sign_certificate_request" "sign_certificate_request_example" {
  # router = "my-router"  # which router to target; omit for the default
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `params` - (Optional, Sensitive) Type: `map`. Parameters of the command, sent to RouterOS as they are. Keys with dots are allowed. Example: { ca = "my-ca", name = "new-cert" }.
* `target_id` - (Optional) Type: `string`. RouterOS `.id` of the row the command works on. Commands that work on one row need it.
* `trigger` - (Optional) Type: `string`. Change it to run the command again.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `output` - (Read-only, Sensitive) Type: `list`. Rows the command returned.
* `id` - (Read-only) Type: `string`. Random identifier of this run.
