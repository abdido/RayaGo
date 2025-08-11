package api

import "time"

func ComputeCheckin(prevLast *time.Time, prevPoints int64, prevStreak int) (newStreak int, pointsAwarded int, newPoints int64, newLevel int) {
  now := time.Now().UTC()
  if prevLast != nil && isYesterdayUTC(*prevLast, now) {
    newStreak = prevStreak + 1
  } else {
    newStreak = 1
  }

  basePoints := 10
  bonus := 0
  if newStreak%7 == 0 {
    bonus = 50
  }
  pointsAwarded = basePoints + bonus
  newPoints = prevPoints + int64(pointsAwarded)
  newLevel = 1 + int(newPoints/100)
  return
}

func sameDayUTC(a, b time.Time) bool {
  ay, am, ad := a.UTC().Date()
  by, bm, bd := b.UTC().Date()
  return ay==by && am==bm && ad==bd
}

func isYesterdayUTC(prev, now time.Time) bool {
  y := now.AddDate(0,0,-1)
  py, pm, pd := prev.UTC().Date()
  yy, ym, yd := y.UTC().Date()
  return py==yy && pm==ym && pd==yd
}
