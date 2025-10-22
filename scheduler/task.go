package scheduler

import "time"

type Task struct {
	ID       int
	Name     string
	Action   func()
	Interval time.Duration // 0 for one time tasks
	timer    *time.Timer   // for one time tasks
	ticker   *time.Ticker  // for recurring tasks
	stop     chan bool
}
