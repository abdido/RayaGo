package api

import (
  "context"
  "net/http"
  "strings"
  "fmt"

  "github.com/golang-jwt/jwt/v5"
)

type ctxKey string

const ctxUserIDKey = ctxKey("user_id")

func (a *API) AuthMiddleware(next http.Handler) http.Handler {
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    auth := r.Header.Get("Authorization")
    if auth == "" {
      http.Error(w, "missing auth", http.StatusUnauthorized); return
    }
    parts := strings.SplitN(auth, " ", 2)
    if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
      http.Error(w, "invalid auth header", http.StatusUnauthorized); return
    }
    tokenStr := parts[1]
    token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
      if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
        return nil, fmt.Errorf("unexpected signing method")
      }
      return a.JWTSecret, nil
    })
    if err != nil || !token.Valid {
      http.Error(w, "invalid token", http.StatusUnauthorized); return
    }
    claims := token.Claims.(jwt.MapClaims)
    sub, ok := claims["sub"].(float64)
    if !ok {
      http.Error(w, "invalid token claims", http.StatusUnauthorized); return
    }
    ctx := context.WithValue(r.Context(), ctxUserIDKey, int64(sub))
    next.ServeHTTP(w, r.WithContext(ctx))
  })
}

func getUserIDFromCtx(r *http.Request) int64 {
  v := r.Context().Value(ctxUserIDKey)
  if v == nil {
    return 0
  }
  return v.(int64)
}
