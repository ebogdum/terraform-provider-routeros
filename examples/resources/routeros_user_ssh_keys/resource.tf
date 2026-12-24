resource "routeros_user_ssh_keys" "ssh_keys_example" {
  # router = "my-router"  # which router to target; omit for the default
  user = "admin"
  key  = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAABAgMEBQYHCAkKCwwNDg8QERITFBUWFxgZGhscHR4f admin@laptop"
}
