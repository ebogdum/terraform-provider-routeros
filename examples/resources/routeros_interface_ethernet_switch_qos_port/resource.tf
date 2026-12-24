resource "routeros_interface_ethernet_switch_qos_port" "uplink" {
  name    = "ether1"
  profile = "default"
}
