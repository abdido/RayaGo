package main

import (
  "log"
  "net/http"
  "os"
  "time"

  "github.com/go-chi/chi/v5"
  "github.com/jmoiron/sqlx"
  _ "github.com/lib/pq"

  "rayago/internal/api"
)

func main() {
  dbUrl := os.Getenv("DATABASE_URL")
  if dbUrl == "" {
    log.Fatal("DATABASE_URL not set")
  }
  db, err := sqlx.Connect("postgres", dbUrl)
  if err != nil {
    log.Fatalf("db connect: %v", err)
  }
  defer db.Close()

  jwtSecret := os.Getenv("JWT_SECRET")
  if jwtSecret == "" {
    log.Println("WARNING: JWT_SECRET is empty; set for production")
  }

  srvAPI := api.NewAPI(db, []byte(jwtSecret))

  r := chi.NewRouter()

  r.Post("/api/v1/auth/register", srvAPI.Register)
  r.Post("/api/v1/auth/login", srvAPI.Login)

  r.Group(func(r chi.Router) {
    r.Use(srvAPI.AuthMiddleware)
    r.Get("/api/v1/users/me", srvAPI.Me)
    r.Post("/api/v1/checkin", srvAPI.Checkin)
    r.Get("/api/v1/checkin/history", srvAPI.CheckinHistory)
    r.Get("/api/v1/leaderboard", srvAPI.Leaderboard)
    r.Get("/api/v1/badges", srvAPI.Badges)
  })

  srv := &http.Server{
    Addr:         ":8080",
    Handler:      r,
    ReadTimeout:  15 * time.Second,
    WriteTimeout: 15 * time.Second,
  }

  log.Println("RayaGo! backend running on :8080")
  log.Fatal(srv.ListenAndServe())
}
