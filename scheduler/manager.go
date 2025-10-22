package scheduler

import "sync"

// Manager is the orchestrator for scheduling tasks
// basically it will hold a list of tasks, manage their lifecycle, and have all ops
// without manager we can run in main.go but that will be messy u cant access tasks, stop the task and much more

type Manager struct {
	tasks  map[int]*Task
	mu     sync.Mutex
	nextID int
}
