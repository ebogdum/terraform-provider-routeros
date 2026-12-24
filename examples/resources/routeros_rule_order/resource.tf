resource "routeros_ip_firewall_filter" "established" {
  chain            = "input"
  action           = "accept"
  connection_state = "established,related"
}

resource "routeros_ip_firewall_filter" "ssh" {
  chain    = "input"
  action   = "accept"
  protocol = "tcp"
  dst_port = "22"
}

resource "routeros_ip_firewall_filter" "drop_wan" {
  chain        = "input"
  action       = "drop"
  in_interface = "ether1"
}

resource "routeros_rule_order" "input" {
  menu = "/ip/firewall/filter"
  sequence = [
    routeros_ip_firewall_filter.established.id,
    routeros_ip_firewall_filter.ssh.id,
    routeros_ip_firewall_filter.drop_wan.id,
  ]
}
