resource "routeros_interface_ethernet_switch_qos_profile" "voice" {
  name          = "voice"
  dscp          = "46"
  traffic_class = "5"
}
