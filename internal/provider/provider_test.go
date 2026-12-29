package provider

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func testToken(t *testing.T, audience any) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	claims := map[string]any{"sub": "test"}
	if audience != nil {
		claims["aud"] = audience
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	return header + "." + base64.RawURLEncoding.EncodeToString(payload) + ".signature"
}

func TestResolveProviderConfig(t *testing.T) {
	t.Setenv("EZOIDC_TOKEN", "")
	t.Setenv("EZOIDC_TOKEN_PATH", "")
	t.Setenv("EZOIDC_HOST", "")

	t.Run("configured token and host", func(t *testing.T) {
		host, token, diags := resolveProviderConfig(providerModel{
			Host:  types.StringValue("https://ezoidc.example.com"),
			Token: types.StringValue("my-token"),
		})
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if host != "https://ezoidc.example.com" || token != "my-token" {
			t.Fatalf("unexpected result: host=%q token=%q", host, token)
		}
	})

	t.Run("token path", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "token")
		if err := os.WriteFile(path, []byte("  file-token\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		host, token, diags := resolveProviderConfig(providerModel{
			Host:      types.StringValue("https://ezoidc.example.com"),
			TokenPath: types.StringValue(path),
		})
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if host != "https://ezoidc.example.com" || token != "file-token" {
			t.Fatalf("unexpected result: host=%q token=%q", host, token)
		}
	})

	t.Run("env token and audience host", func(t *testing.T) {
		token := testToken(t, "https://ezoidc.example.com")
		t.Setenv("EZOIDC_TOKEN", token)
		host, gotToken, diags := resolveProviderConfig(providerModel{})
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if host != "https://ezoidc.example.com" || gotToken != token {
			t.Fatalf("unexpected result: host=%q token=%q", host, gotToken)
		}
	})

	t.Run("audience array", func(t *testing.T) {
		token := testToken(t, []string{"https://ezoidc.example.com", "https://other.example.com"})
		t.Setenv("EZOIDC_TOKEN", token)
		host, _, diags := resolveProviderConfig(providerModel{})
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if host != "https://ezoidc.example.com" {
			t.Fatalf("unexpected host: %q", host)
		}
	})

	t.Run("env host and token path env", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "token")
		if err := os.WriteFile(path, []byte("env-file-token"), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("EZOIDC_TOKEN_PATH", path)
		t.Setenv("EZOIDC_HOST", "http://localhost:3501")
		host, token, diags := resolveProviderConfig(providerModel{})
		if diags.HasError() {
			t.Fatalf("unexpected diagnostics: %v", diags)
		}
		if host != "http://localhost:3501" || token != "env-file-token" {
			t.Fatalf("unexpected result: host=%q token=%q", host, token)
		}
	})

	t.Run("missing token", func(t *testing.T) {
		_, _, diags := resolveProviderConfig(providerModel{})
		if !diags.HasError() {
			t.Fatal("expected error diagnostics")
		}
		if !strings.Contains(diags.Errors()[0].Detail(), "EZOIDC_TOKEN") {
			t.Fatalf("unexpected diagnostic: %v", diags.Errors()[0])
		}
	})

	t.Run("missing host and malformed token", func(t *testing.T) {
		_, _, diags := resolveProviderConfig(providerModel{Token: types.StringValue("not-a-jwt")})
		if !diags.HasError() {
			t.Fatal("expected error diagnostics")
		}
		if !strings.Contains(diags.Errors()[0].Summary(), "Missing ezoidc host") {
			t.Fatalf("unexpected diagnostic: %v", diags.Errors()[0])
		}
	})
}
