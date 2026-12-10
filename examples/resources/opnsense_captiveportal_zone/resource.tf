resource "opnsense_captiveportal_zone" "guest" {
  interfaces   = ["opt2"]
  description  = "guest wifi"
  auth_servers = ["Local Database"]
  template     = opnsense_captiveportal_template.guest.id
  idle_timeout = 60

  # Only this login page may call the portal API from the browser
  cors_policy  = "listed"
  cors_origins = ["https://login.example.com"]
}
