// Generate a fresh tls-crypt key on every run.
// The key is never written to Terraform state.
ephemeral "opnsense_openvpn_generate_key" "tls_crypt" {
  key_type = "tls-crypt"
}

// Ephemeral values can only be consumed by other ephemeral blocks, provider
// configuration or write-only attributes, never by a regular resource
// argument. Here the key is stored in Vault through a write-only attribute;
// bump data_json_wo_version to store a new key.
resource "vault_kv_secret_v2" "openvpn_tls_crypt" {
  mount = "secret"
  name  = "openvpn/tls-crypt"

  data_json_wo = jsonencode({
    key = ephemeral.opnsense_openvpn_generate_key.tls_crypt.key
  })
  data_json_wo_version = 1
}
