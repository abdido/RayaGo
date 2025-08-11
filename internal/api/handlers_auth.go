package api

import (
  "encoding/json"
  "net/http"
  "time"

  "golang.org/x/crypto/bcrypt"
  "github.com/golang-jwt/jwt/v5"
)

type registerReq struct {
  Name     string ` + "`json:"name"`" + `
  Email    string ` + "`json:"email"`" + `
  Password string ` + "`json:"password"`" + `
}

func (a *API) Register(w http.ResponseWriter, r *http.Request) {
  var req registerReq
  if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
    http.Error(w, "invalid request", http.StatusBadRequest); return
  }
  if req.Email == "" || req.Password == "" || req.Name == "" {
    http.Error(w, "name/email/password required", http.StatusBadRequest); return
  }

  pw, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
  if err != nil {
    http.Error(w, "server error", http.StatusInternalServerError); return
  }

  _, err = a.DB.Exec(` + "`INSERT INTO users (name, email, password_hash) VALUES ($1,$2,$3)`" + `, req.Name, req.Email, string(pw))
  if err != nil {
    http.Error(w, "email already used or db error", http.StatusBadRequest); return
  }

  w.WriteHeader(http.StatusCreated)
  json.NewEncoder(w).Encode(map[string]interface{}{"ok": true})
}

type loginReq struct {
  Email    string ` + "`json:"email"`" + `
  Password string ` + "`json:"password"`" + `
}

func (a *API) Login(w http.ResponseWriter, r *http.Request) {
  var req loginReq
  if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
    http.Error(w, "invalid request", http.StatusBadRequest); return
  }

  var user User
  if err := a.DB.Get(&user, "SELECT id, password_hash FROM users WHERE email=$1", req.Email); err != nil {
    http.Error(w, "invalid credentials", http.StatusUnauthorized); return
  }

  if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
    http.Error(w, "invalid credentials", http.StatusUnauthorized); return
  }

  claims := jwt.MapClaims{
    "sub": user.ID,
    "exp": time.Now().Add(24 * time.Hour).Unix(),
  }
  token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
  signed, err := token.SignedString(a.JWTSecret)
  if err != nil {
    http.Error(w, "token error", http.StatusInternalServerError); return
  }

  json.NewEncoder(w).Encode(map[string]interface{}{"token": signed})
}
