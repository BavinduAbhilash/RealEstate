package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/cryptogate/realestate/packages/go-common/httpservice"
	gatewayauth "github.com/cryptogate/realestate/services/api-gateway/internal/auth"
)

type contextKey string

const PrincipalContextKey contextKey = "principal"

func RequireFirebaseAuth(verifier gatewayauth.Verifier, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r.Header.Get("Authorization"))
		principal, err := verifier.VerifyIDToken(r.Context(), token)
		if err != nil {
			httpservice.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "valid Firebase ID token required",
			})
			return
		}

		ctx := context.WithValue(r.Context(), PrincipalContextKey, principal)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func PrincipalFromContext(ctx context.Context) (*gatewayauth.Principal, bool) {
	principal, ok := ctx.Value(PrincipalContextKey).(*gatewayauth.Principal)
	return principal, ok
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if strings.HasPrefix(header, prefix) {
		return strings.TrimSpace(strings.TrimPrefix(header, prefix))
	}
	return strings.TrimSpace(header)
}
