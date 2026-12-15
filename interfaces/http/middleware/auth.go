package middleware

import (
	"net/http"
	"strings"

	"taller-frenos-api/application"
	"taller-frenos-api/domain"
	"taller-frenos-api/interfaces/http/handlers"
)

func RequireAuth(authUC *application.AuthUseCase) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				handlers.WriteError(w, domain.ErrNoAutorizado)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				handlers.WriteError(w, domain.ErrNoAutorizado)
				return
			}

			claims, err := authUC.ValidarAccessToken(strings.TrimSpace(parts[1]))
			if err != nil {
				handlers.WriteError(w, err)
				return
			}

			ctx := application.WithUserClaims(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(rolesPermitidos ...string) func(http.Handler) http.Handler {
	permitidos := make(map[string]bool, len(rolesPermitidos))
	for _, rol := range rolesPermitidos {
		permitidos[rol] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := application.GetUserClaims(r.Context())
			if !ok {
				handlers.WriteError(w, domain.ErrNoAutorizado)
				return
			}

			if !permitidos[claims.Rol] {
				handlers.WriteError(w, domain.ErrProhibido)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
