package main

import (
	"fmt"
	"time"
)

// Pomodoro rules:
// 2.5hr groups
// 4 * (25min work, 5min break) = 2hr
// 30min break

type SessionType int


const (
	TimeWork = 25 * time.Minute
	TimeShort = 5 * time.Minute
	TimeLong = 30 * time.Minute
	SessionWork SessionType = iota
	SessionShort
	SessionLong
)

func prettify(d time.Duration) string {
	return fmt.Sprintf("%d:%d", int(d.Minutes()), int(d.Seconds()) % 60)
}

// func countdown(d time.Duration) {
// 	ticker := time.NewTicker(time.second)
// }

func main() {
	fmt.Print(prettify(TimeWork))
}
