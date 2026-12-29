# terraform-provider-ezoidc

[![GitHub Tag](https://img.shields.io/github/v/tag/ezoidc/terraform-provider-ezoidc?label=Terraform+Provider)](https://registry.terraform.io/providers/ezoidc/ezoidc/latest/docs) &nbsp;
[![Build](https://img.shields.io/github/actions/workflow/status/ezoidc/terraform-provider-ezoidc/test.yml?label=CI)](https://github.com/ezoidc/terraform-provider-ezoidc/actions/workflows/test.yml?query=branch%3Amain&label=CI)

Terraform provider for [ezoidc](https://github.com/ezoidc/ezoidc).

## Example

```terraform
provider "ezoidc" {
  # By default, it uses EZOIDC_TOKEN if set.
  # Otherwise, configure `token`, `token_path` and `host`.
}

ephemeral "ezoidc_variables" "current" {
  params = {
    environment = "production"
  }
}

resource "aws_ssm_parameter" "example" {
  name             = "/example/api-key"
  type             = "SecureString"
  value_wo         = ephemeral.ezoidc_variables.current.values["api_key"]
  value_wo_version = 1
}
```
