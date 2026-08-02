package main

import (
	"context"
	"log"
	"net/http"

	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	gatewayapi "github.com/cryptogate/realestate/services/api-gateway/internal/api"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
)

func main() {
	ctx := context.Background()
	verifier, err := gatewayauth.NewVerifierFromEnv(ctx)
	if err != nil {
		log.Fatalf("create auth verifier: %v", err)
	}

	cfg := httpservice.ConfigFromEnv("api-gateway", 8080, "")
	err = httpservice.Run(ctx, cfg, func(mux *http.ServeMux) {
		gatewayapi.Register(mux, verifier)
	})
	if err != nil {
		log.Fatal(err)
	}
}
