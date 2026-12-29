data "ezoidc_variables" "current" {
  params = {
    environment = "production"
  }
}

output "values" {
  value     = data.ezoidc_variables.current.values
  sensitive = true
}

output "exports" {
  value     = data.ezoidc_variables.current.exports
  sensitive = true
}
