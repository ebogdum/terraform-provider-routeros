resource "routeros_ip_cloud_back_to_home_user" "back_to_home_user_example" {
  # router = "my-router"  # which router to target; omit for the default
  comment  = "managed by terraform"
  disabled = false

  # Optional attributes (uncomment as needed):
  # allow_lan = false
  # expires = "replace-me"
  # name = "tf-example"
  # private_key = "REDACTED"
  # public_key = "REDACTED"
}
