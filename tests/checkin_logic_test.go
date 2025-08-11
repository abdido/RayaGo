package api_test

import (
  "testing"
  "time"

  "rayago/internal/api"
)

func TestComputeCheckin_First(t *testing.T) {
  var prev *time.Time = nil
  newStreak, pointsAwarded, newPoints, newLevel := api.ComputeCheckin(prev, 0, 0)
  if newStreak != 1 { t.Fatalf("expected streak 1, got %d", newStreak) }
  if pointsAwarded != 10 { t.Fatalf("expected 10 pts, got %d", pointsAwarded) }
  if newPoints != 10 { t.Fatalf("expected total 10, got %d", newPoints) }
  if newLevel != 1 { t.Fatalf("expected level 1, got %d", newLevel) }
}

func TestComputeCheckin_7dayBonus(t *testing.T) {
  now := time.Now().UTC()
  prev := now.AddDate(0,0,-1)
  newStreak, pointsAwarded, newPoints, newLevel := api.ComputeCheckin(&prev, 60, 6)
  if newStreak != 7 { t.Fatalf("expected streak 7, got %d", newStreak) }
  if pointsAwarded != 60 {
    t.Fatalf("expected 60 pts, got %d", pointsAwarded)
  }
  if newPoints != 120 { t.Fatalf("expected total 120, got %d", newPoints) }
  if newLevel != 2 { t.Fatalf("expected level 2 (>=100), got %d", newLevel) }
}
