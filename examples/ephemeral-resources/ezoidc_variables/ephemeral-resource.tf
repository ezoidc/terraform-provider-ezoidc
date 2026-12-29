ephemeral "ezoidc_variables" "current" {
  params = {
    environment = "production"
  }
}

# Ephemeral values can be referenced in other ephemeral contexts, such as
# provider configuration:
#
# provider "ezoidc" {
#   alias = "secondary"
#   host  = "https://ezoidc.example.com"
#   token = ephemeral.ezoidc_variables.current.exports["API_KEY"]
# }
