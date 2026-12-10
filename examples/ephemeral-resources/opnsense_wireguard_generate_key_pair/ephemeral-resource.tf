// Generate a fresh WireGuard key pair on the firewall on every run.
// The keys are never written to Terraform state.
ephemeral "opnsense_wireguard_generate_key_pair" "peer" {}

// Ephemeral values can only be consumed by other ephemeral blocks, provider
// configuration or write-only attributes, never by a regular resource
// argument. Here the key pair is stored in Vault through a write-only
// attribute; bump data_json_wo_version to store a new pair.
resource "vault_kv_secret_v2" "wireguard_peer" {
  mount = "secret"
  name  = "wireguard/peer"

  data_json_wo = jsonencode({
    private_key = ephemeral.opnsense_wireguard_generate_key_pair.peer.private_key
    public_key  = ephemeral.opnsense_wireguard_generate_key_pair.peer.public_key
  })
  data_json_wo_version = 1
}
