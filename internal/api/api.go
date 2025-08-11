package api

import (
  "github.com/jmoiron/sqlx"
)

type API struct {
  DB        *sqlx.DB
  JWTSecret []byte
}

func NewAPI(db *sqlx.DB, jwtSecret []byte) *API {
  return &API{DB: db, JWTSecret: jwtSecret}
}
