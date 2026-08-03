package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
	"github.com/cryptogate/realestate/services/api-gateway/internal/composition"
)

func main() {
	ctx := context.Background()
	verifier, err := gatewayauth.NewVerifierFromEnv(ctx)
	if err != nil {
		log.Fatalf("create auth verifier: %v", err)
	}

	cfg := httpservice.ConfigFromEnv("api-gateway", 8080, "")
	err = httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		composition.ComposeGatewayAPISlices(verifier).RegisterRoutes(mux)
	})
	if err != nil {
		log.Fatal(err)
	}
}
