package api

import "time"

type User struct {
  ID            int64      ` + "`db:"id" json:"id"`" + `
  Name          string     ` + "`db:"name" json:"name"`" + `
  Email         string     ` + "`db:"email" json:"email"`" + `
  PasswordHash  string     ` + "`db:"password_hash" json:"-"`" + `
  Points        int64      ` + "`db:"points" json:"points"`" + `
  Level         int        ` + "`db:"level" json:"level"`" + `
  CurrentStreak int        ` + "`db:"current_streak" json:"current_streak"`" + `
  LastCheckinAt *time.Time ` + "`db:"last_checkin_at" json:"last_checkin_at,omitempty"`" + `
  CreatedAt     time.Time  ` + "`db:"created_at" json:"created_at"`" + `
}

type Badge struct {
  ID             int64     ` + "`db:"id" json:"id"`" + `
  Name           string    ` + "`db:"name" json:"name"`" + `
  Description    string    ` + "`db:"description" json:"description"`" + `
  ConditionType  string    ` + "`db:"condition_type" json:"condition_type"`" + `
  ConditionValue int       ` + "`db:"condition_value" json:"condition_value"`" + `
  Icon           string    ` + "`db:"icon" json:"icon"`" + `
  CreatedAt      time.Time ` + "`db:"created_at" json:"created_at"`" + `
}
