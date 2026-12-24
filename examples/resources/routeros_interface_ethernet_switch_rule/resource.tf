resource "routeros_interface_ethernet_switch_rule" "rule_example" {
  # router = "my-router"  # which router to target; omit for the default
  switch          = "switch1"
  ports           = "ether2"
  src_mac_address = "02:00:00:00:00:01/FF:FF:FF:FF:FF:FF"
  redirect_to_cpu = true
  comment         = "managed by terraform"
}
