package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type ctxKey int

const authClaimsKey ctxKey = 1

// AuthClaims are the normalized JWT claims we care about.
type AuthClaims struct {
	UserID  int64
	Email   string
	Name    string
	IsAdmin bool
}

func GetAuthClaims(ctx context.Context) (AuthClaims, bool) {
	v := ctx.Value(authClaimsKey)
	claims, ok := v.(AuthClaims)
	return claims, ok
}

func GetUserID(ctx context.Context) (int64, bool) {
	claims, ok := GetAuthClaims(ctx)
	if !ok {
		return 0, false
	}
	return claims.UserID, true
}

func IsAdmin(ctx context.Context) bool {
	claims, ok := GetAuthClaims(ctx)
	return ok && claims.IsAdmin
}

func toInt64(v any) (int64, bool) {
	switch x := v.(type) {
	case float64:
		return int64(x), true
	case float32:
		return int64(x), true
	case int:
		return int64(x), true
	case int64:
		return x, true
	case json.Number:
		i, err := x.Int64()
		if err != nil {
			return 0, false
		}
		return i, true
	default:
		return 0, false
	}
}

func JWTAuth(secret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if !strings.HasPrefix(auth, "Bearer ") {
				writeUnauthorized(w)
				return
			}

			tokenStr := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			if tokenStr == "" {
				writeUnauthorized(w)
				return
			}

			claims := jwt.MapClaims{}
			token, err := jwt.ParseWithClaims(
				tokenStr,
				claims,
				func(t *jwt.Token) (interface{}, error) {
					if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, jwt.ErrTokenSignatureInvalid
					}
					return secret, nil
				},
				jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			)

			if err != nil || !token.Valid {
				writeUnauthorized(w)
				return
			}

			userID, ok := toInt64(claims["user_id"])
			if !ok || userID <= 0 {
				writeUnauthorized(w)
				return
			}

			email, _ := claims["email"].(string)
			name, _ := claims["name"].(string)
			isAdmin, _ := claims["is_admin"].(bool)

			ctx := context.WithValue(r.Context(), authClaimsKey, AuthClaims{
				UserID:  userID,
				Email:   email,
				Name:    name,
				IsAdmin: isAdmin,
			})

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"message": "unauthorized",
	})
}
