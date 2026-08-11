package search

import (
	"time"
)

type TimeManager struct {
	startTime  time.Time
	hardLimit  time.Duration
	softLimit  time.Duration
	allocated  time.Duration
}

func NewTimeManager(movetime time.Duration, wtime, btime time.Duration, movestogo int, sideToMove uint8) *TimeManager {
	if movetime > 0 {
		return &TimeManager{
			startTime: time.Now(),
			hardLimit: movetime,
			softLimit: movetime,
			allocated: movetime,
		}
	}

	var timeLeft time.Duration
	if sideToMove == 0 {
		timeLeft = wtime
	} else {
		timeLeft = btime
	}

	if movestogo == 0 {
		movestogo = 40
	}

	allocated := timeLeft / time.Duration(movestogo)
	if allocated < 1*time.Millisecond {
		allocated = 1 * time.Millisecond
	}
	hardLimit := timeLeft - 100*time.Millisecond
	if hardLimit < allocated {
		hardLimit = allocated
	}
	softLimit := allocated * 3 / 2

	return &TimeManager{
		startTime: time.Now(),
		hardLimit: hardLimit,
		softLimit: softLimit,
		allocated: allocated,
	}
}

func (tm *TimeManager) IsTimeLeft() bool {
	if tm == nil {
		return true
	}
	return time.Since(tm.startTime) < tm.hardLimit
}

func (tm *TimeManager) ShouldStopSearch() bool {
	if tm == nil {
		return false
	}
	return time.Since(tm.startTime) > tm.softLimit
}
