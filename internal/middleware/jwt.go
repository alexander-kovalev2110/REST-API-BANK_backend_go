package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const CustomerIDKey contextKey = "customer_id"

func JWTMiddleware(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				WriteJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Authorization header missing"})
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				WriteJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Invalid authorization header format"})
				return
			}

			tokenString := parts[1]
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				WriteJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Invalid token"})
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				WriteJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Invalid token claims"})
				return
			}

			rawID, ok := claims["customer_id"]
			if !ok {
				WriteJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Invalid token claims"})
				return
			}

			var customerID int64
			switch v := rawID.(type) {
			case float64:
				customerID = int64(v)
			case int64:
				customerID = v
			default:
				WriteJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Invalid token claims"})
				return
			}
			if customerID <= 0 {
				WriteJSON(w, http.StatusUnauthorized, ErrorResponse{Error: "Invalid token claims"})
				return
			}

			ctx := context.WithValue(r.Context(), CustomerIDKey, customerID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetCustomerID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(CustomerIDKey).(int64)
	return id, ok
}
