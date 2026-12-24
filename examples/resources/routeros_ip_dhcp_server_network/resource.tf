resource "routeros_ip_dhcp_server_network" "network_example" {
  # router = "my-router"  # which router to target; omit for the default
  address = "10.255.255.0/30"

  comment = "managed by terraform"

  # Optional attributes (uncomment as needed):
  # boot_file_name = "replace-me"
  # caps_manager = "replace-me"
  # dhcp_option = "replace-me"
  # dhcp_option_set = "4.294967295e+09"
  # dns_server = "1.1.1.1,8.8.8.8"
  # domain = "example.local"
  # gateway = "10.255.255.1"
  # netmask = "255.255.255.0"
  # next_server = "replace-me"
  # ntp_server = "pool.ntp.org"
  # wins_server = "replace-me"
}
