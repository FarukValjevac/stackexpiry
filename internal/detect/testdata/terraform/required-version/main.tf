terraform {
  required_version = "~> 1.5"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

module "x" {
  source           = "./x"
  required_version = "0.12" # not in a terraform block
}
