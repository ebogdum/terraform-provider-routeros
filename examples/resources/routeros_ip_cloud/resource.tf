resource "routeros_ip_cloud" "cloud_example" {
  # router = "my-router"  # which router to target; omit for the default

  # Optional attributes (uncomment as needed):
  # back_to_home_vpn = "replace-me"
  # ddns_enabled = "replace-me"
  # ddns_update_interval = "replace-me"
  # public_address_ivp6 = "replace-me"
  # update_time = false
  # vpn_peer_private_key = "REDACTED"
  # vpn_prefer_relay_code = "replace-me"
}
