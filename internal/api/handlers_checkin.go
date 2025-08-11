package api

import (
  "database/sql"
  "encoding/json"
  "net/http"
  "time"
)

func (a *API) Checkin(w http.ResponseWriter, r *http.Request) {
  userID := getUserIDFromCtx(r)
  if userID == 0 {
    http.Error(w, "unauthorized", http.StatusUnauthorized); return
  }

  tx, err := a.DB.Beginx()
  if err != nil { http.Error(w, "server error", http.StatusInternalServerError); return }
  defer tx.Rollback()

  var user User
  err = tx.Get(&user, "SELECT id, last_checkin_at, points, current_streak FROM users WHERE id=$1 FOR UPDATE", userID)
  if err != nil {
    if err == sql.ErrNoRows {
      http.Error(w, "user not found", http.StatusNotFound); return
    }
    http.Error(w, "db error", http.StatusInternalServerError); return
  }

  now := time.Now().UTC()
  if user.LastCheckinAt != nil && sameDayUTC(*user.LastCheckinAt, now) {
    http.Error(w, "sudah check-in hari ini", http.StatusBadRequest); return
  }

  var prevLast *time.Time
  if user.LastCheckinAt != nil {
    prevLast = user.LastCheckinAt
  }
  newStreak, pointsAwarded, newPoints, newLevel := ComputeCheckin(prevLast, user.Points, user.CurrentStreak)

  if _, err := tx.Exec("INSERT INTO checkins (user_id, checked_at, source, points_awarded) VALUES ($1,$2,$3,$4)",
    userID, now, "web", pointsAwarded); err != nil {
    http.Error(w, "db error", http.StatusInternalServerError); return
  }

  if _, err := tx.Exec("UPDATE users SET points=$1, level=$2, current_streak=$3, last_checkin_at=$4 WHERE id=$5",
    newPoints, newLevel, newStreak, now, userID); err != nil {
    http.Error(w, "db error", http.StatusInternalServerError); return
  }

  var newBadges []Badge
  if user.Points == 0 {
    var b Badge
    err = tx.Get(&b, "SELECT id, name, description, condition_type, condition_value, icon, created_at FROM badges WHERE condition_type='first_checkin' LIMIT 1")
    if err == nil {
      if _, err := tx.Exec("INSERT INTO user_badges (user_id, badge_id) VALUES ($1,$2) ON CONFLICT DO NOTHING", userID, b.ID); err == nil {
        newBadges = append(newBadges, b)
      }
    }
  }

  if newStreak > 0 {
    var b Badge
    err = tx.Get(&b, "SELECT id, name, description, condition_type, condition_value, icon, created_at FROM badges WHERE condition_type='streak' AND condition_value=$1 LIMIT 1", newStreak)
    if err == nil {
      if _, err := tx.Exec("INSERT INTO user_badges (user_id, badge_id) VALUES ($1,$2) ON CONFLICT DO NOTHING", userID, b.ID); err == nil {
        newBadges = append(newBadges, b)
      }
    }
  }

  var rows []Badge
  if err := tx.Select(&rows, "SELECT id, name, description, condition_type, condition_value, icon, created_at FROM badges WHERE condition_type='total_points' AND condition_value <= $1", newPoints); err == nil {
    for _, b := range rows {
      if _, err := tx.Exec("INSERT INTO user_badges (user_id, badge_id) VALUES ($1,$2) ON CONFLICT DO NOTHING", userID, b.ID); err == nil {
        newBadges = append(newBadges, b)
      }
    }
  }

  if err := tx.Commit(); err != nil {
    http.Error(w, "commit error", http.StatusInternalServerError); return
  }

  resp := map[string]interface{}{
    "ok": true,
    "message": "Check-in sukses",
    "data": map[string]interface{}{
      "points_awarded": pointsAwarded,
      "total_points": newPoints,
      "current_streak": newStreak,
      "level": newLevel,
      "new_badges": newBadges,
    },
  }
  w.Header().Set("Content-Type", "application/json")
  json.NewEncoder(w).Encode(resp)
}
