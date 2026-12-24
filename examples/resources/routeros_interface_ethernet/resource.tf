resource "routeros_interface_ethernet" "ethernet_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment  = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # advertise = []
  # arp = "disabled"
  # arp_timeout = "1h"
  # combo_mode = "auto"
  # disable_running_check = false
  # fec_mode = "off"
  # ignore_rx_los = false
  # l2_mtu = 0
  # loop_protect = "default"
  # loop_protect_disable_time = "1h"
  # loop_protect_send_interval = "1h"
  # mac_address = "10.99.0.0/24"
  # mtu = 1500
  # name = "tf-example"
  # noautoneg = "replace-me"
  # orig_mac_address = "10.99.0.0/24"
  # poe_out = "off"
  # poe_priority = 0
  # poe_voltage = "auto"
  # power_cycle_interval = "1h"
  # power_cycle_ping_enabled = false
  # rate_select = "low"
  # rx_flow_control = "off"
  # sfp_shutdown_temperature = 0
  # speed = "10m-baset-half"
  # tx_flow_control = "off"
}
