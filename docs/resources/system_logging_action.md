---
subcategory: "System"
page_title: "RouterOS: routeros_system_logging_action"
description: |-
  Manages the RouterOS `/system/logging/action` menu.
---

# Resource: routeros_system_logging_action

Manages the RouterOS `/system/logging/action` menu.

Some RouterOS versions refuse hyphens and underscores in `name`.

## Example Usage

```terraform
resource "routeros_system_logging_action" "action_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # disk_file_count = 0
  # disk_file_name = "replace-me"
  # disk_lines_per_file = 0
  # disk_stop_on_full = false
  # memory_lines = 0
  # memory_stop_on_full = false
  # name = "tf-example"
  # remember = false
  # remote = "replace-me"
  # remote_log_format = "replace-me"
  # remote_port = "443"
  # remote_protocol = "replace-me"
  # src_address = "10.99.0.0/24"
  # target = "replace-me"
  # vrf = "main"
}
```

## Argument Reference

This resource supports the following arguments:

* `router` - (Optional) Type: `string`. Name of the router, as in the `routers` map. Omit to use the default router.
* `add_topics_string` - (Optional) Type: `string`. RouterOS `add-topics-string`.
* `cef_event_delimiter` - (Optional) Type: `string`. RouterOS `cef-event-delimiter`.
* `check_certificate` - (Optional) Type: `string`. RouterOS `check-certificate`.
* `comment` - (Optional) Type: `string`. Free-form comment.
* `disk_file_count` - (Optional) Type: `number`. RouterOS `disk-file-count`.
* `disk_file_name` - (Optional) Type: `string`. RouterOS `disk-file-name`.
* `disk_lines_per_file` - (Optional) Type: `number`. RouterOS `disk-lines-per-file`.
* `disk_stop_on_full` - (Optional) Type: `bool`. RouterOS `disk-stop-on-full`.
* `email_cc` - (Optional) Type: `string`. RouterOS `email-cc`.
* `email_start_tls` - (Optional) Type: `string`. RouterOS `email-start-tls`.
* `email_to` - (Optional) Type: `string`. RouterOS `email-to`.
* `memory_lines` - (Optional) Type: `number`. RouterOS `memory-lines`.
* `memory_stop_on_full` - (Optional) Type: `bool`. RouterOS `memory-stop-on-full`.
* `name` - (Optional) Type: `string`. RouterOS `name`.
* `remember` - (Optional) Type: `bool`. RouterOS `remember`.
* `remote` - (Optional) Type: `string`. RouterOS `remote`.
* `remote_log_format` - (Optional) Type: `string`. RouterOS `remote-log-format`.
* `remote_port` - (Optional) Type: `number`. RouterOS `remote-port`.
* `remote_protocol` - (Optional) Type: `string`. RouterOS `remote-protocol`.
* `script` - (Optional) Type: `string`. RouterOS `script`.
* `src_address` - (Optional) Type: `string`. RouterOS `src-address`.
* `syslog_facility` - (Optional) Type: `string`. RouterOS `syslog-facility`.
* `syslog_severity` - (Optional) Type: `string`. RouterOS `syslog-severity`.
* `syslog_time_format` - (Optional) Type: `string`. RouterOS `syslog-time-format`.
* `target` - (Optional) Type: `string`. RouterOS `target`.
* `vrf` - (Optional) Type: `string`. RouterOS `vrf`.

## Attribute Reference

This resource exports the following attributes in addition to the arguments above:

* `default` - (Read-only) Type: `bool`. RouterOS `default`.
* `id` - (Read-only) Type: `string`. RouterOS `.id` of the row.

## Import

Rows are imported by RouterOS `.id` or by a value that identifies one row, such as its name, optionally prefixed by the router name:

```sh
# Default router, .id = *3
terraform import routeros_system_logging_action.example '*3'

# Named router
terraform import routeros_system_logging_action.example 'home/*3'

# By name
terraform import routeros_system_logging_action.example 'home/my-resource-name'
```
