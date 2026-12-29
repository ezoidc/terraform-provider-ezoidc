provider "ezoidc" {
  # host is optional. It defaults to EZOIDC_HOST if set, otherwise to the
  # audience (aud) claim in the token.
  # host = "https://ezoidc.example.com"

  # Set token or token_path. If omitted, EZOIDC_TOKEN or
  # EZOIDC_TOKEN_PATH is used.
  token = "your-jwt-token"
  # token_path = "/path/to/token"
}
