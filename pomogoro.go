package main

import (
	"fmt"
	"time"
)

// Pomodoro rules:
// 2.5hr groups
// 4 * (25min work, 5min break) = 2hr
// 30min break


const (
	TIME_WORK = 25 * time.Minute
	TIME_SHORT = 5 * time.Minute
	TIME_LONG = 30 * time.Minute
)

func prettify(d time.Duration) string {
	return fmt.Sprintf("%d:%d", int(d.Minutes()), int(d.Seconds()) % 60)
}

func main() {
	fmt.Println(TIME_WORK.String())
	fmt.Print(prettify(TIME_WORK))
	fmt.Printf("%+v", TIME_WORK)

}
