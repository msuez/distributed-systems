# Shared by every unit: disposable local state and a provider that only talks to the emulator.
locals {
  region  = read_terragrunt_config(find_in_parent_folders("region.hcl")).locals.region
  env     = read_terragrunt_config(find_in_parent_folders("env.hcl")).locals
  secrets = "${get_repo_root()}/infra/local/secrets"
}

remote_state {
  backend = "local"
  generate = {
    path      = "backend.tf"
    if_exists = "overwrite"
  }
  config = {
    path = "${local.secrets}/tfstate/${path_relative_to_include()}/terraform.tfstate"
  }
}

generate "provider" {
  path      = "provider.tf"
  if_exists = "overwrite"
  contents  = <<-EOF
    provider "aws" {
      region                      = "${local.region}"
      allowed_account_ids         = ["${local.env.account_id}"]
      shared_credentials_files    = ["${local.secrets}/emulator/9297/emulator_credentials"]
      custom_ca_bundle            = "${local.secrets}/emulator/9297/ca.pem"
      skip_metadata_api_check     = true
      skip_region_validation      = true

      endpoints {
        kms            = "${local.env.endpoint}"
        secretsmanager = "${local.env.endpoint}"
        sts            = "${local.env.endpoint}"
      }

      default_tags {
        tags = {
          Environment = "${local.env.name}"
          Service     = "distributed-systems"
          ManagedBy   = "terraform"
        }
      }
    }
  EOF
}
