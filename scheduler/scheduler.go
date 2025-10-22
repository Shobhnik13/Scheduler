package scheduler

import (
	"time"
)

func NewManager() *Manager {
	return &Manager{
		tasks: make(map[int]*Task),
	}
}

// schedule one time
// this is a method of manager just like class method
// so in synatx we use (m *Manager) before function name
// which means this function is a method of Manager type

func (m *Manager) ScheduleOneTime(name string, action func(), delay time.Duration) int {
	// lock the manager to prevent concurrent access
	m.mu.Lock()
	defer m.mu.Unlock()

	// assign a unique ID to the task
	taskID := m.nextID
	m.nextID++

	task := &Task{
		ID:     taskID,
		Name:   name,
		Action: action,
		timer:  time.NewTimer(delay),
		stop:   make(chan bool),
	}

	// add task to the manager's task list
	m.tasks[taskID] = task

	// start the task in a separate goroutine
	go func() {
		// now 2 things can happen
		// timer can fire and then execute action
		// or stop channel can receive signal to stop the task
		select {
		case <-task.timer.C:
			action()
			m.StopTask(taskID)
		case <-task.stop:
			task.timer.Stop()
		}
	}()
	return taskID
}

// ScheduleRecurring schedules a recurring task
func (m *Manager) ScheduleRecurring(name string, action func(), interval time.Duration) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	taskID := m.nextID
	m.nextID++

	task := &Task{
		ID:       taskID,
		Name:     name,
		Action:   action,
		Interval: interval,
		ticker:   time.NewTicker(interval),
		stop:     make(chan bool),
	}

	m.tasks[taskID] = task
	go func() {
		for {
			select {
			case <-task.ticker.C:
				action()
			case <-task.stop:
				task.ticker.Stop()
				return
			}
		}
	}()
	return taskID
}

// StopTask stops a scheduled task by its ID
func (m *Manager) StopTask(taskID int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// find that this task exists in manager
	task, exists := m.tasks[taskID]
	if !exists {
		return
	}

	// make the timer or ticker stop and remove task from manager
	if task.ticker != nil {
		task.ticker.Stop()
	}

	if task.timer != nil {
		task.timer.Stop()
	}

	// now we have done stopping the timer or ticker
	// just send a signal to stop channel to notify goroutine to exit
	close(task.stop)

	// finally remove task from manager's task list
	delete(m.tasks, taskID)
}

// List All ACTIVE Tasks

func (m *Manager) ListTasks() []string {
	m.mu.Lock()
	defer m.mu.Unlock()

	taskNames := []string{}

	for _, task := range m.tasks {
		taskNames = append(taskNames, task.Name)
	}
	return taskNames
}
