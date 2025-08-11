package api

import (
  "encoding/json"
  "net/http"
)

func (a *API) Me(w http.ResponseWriter, r *http.Request) {
  userID := getUserIDFromCtx(r)
  var user User
  if err := a.DB.Get(&user, "SELECT id, name, email, points, level, current_streak, last_checkin_at, created_at FROM users WHERE id=$1", userID); err != nil {
    http.Error(w, "not found", http.StatusNotFound); return
  }
  json.NewEncoder(w).Encode(user)
}

func (a *API) Badges(w http.ResponseWriter, r *http.Request) {
  var badges []Badge
  if err := a.DB.Select(&badges, "SELECT id, name, description, condition_type, condition_value, icon, created_at FROM badges ORDER BY id"); err != nil {
    http.Error(w, "db error", http.StatusInternalServerError); return
  }
  json.NewEncoder(w).Encode(badges)
}
