include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "${get_repo_root()}/infra/modules//secrets"
}

dependency "kms" {
  config_path = "../kms"
  mock_outputs = {
    key_arn = "arn:aws:kms:us-east-1:000000000000:key/00000000-0000-0000-0000-000000000000"
  }
  mock_outputs_allowed_terraform_commands = ["init", "validate", "plan"]
}

locals {
  values = jsondecode(file("${get_repo_root()}/infra/local/secrets/values.json"))
}

inputs = {
  names         = keys(local.values)
  secret_values = local.values
  kms_key_arn   = dependency.kms.outputs.key_arn
}
