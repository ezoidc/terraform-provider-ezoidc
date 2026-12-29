package main

import (
	"context"
	"log"

	"github.com/ezoidc/terraform-provider-ezoidc/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

// version is set at build time via -ldflags.
var version = "dev"

func main() {
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address: "registry.terraform.io/ezoidc/ezoidc",
	})
	if err != nil {
		log.Fatal(err)
	}
}
