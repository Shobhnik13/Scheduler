package main

import (
	"fmt"
	"scheduler/scheduler"
	"time"
)

func main() {

	fmt.Println("Scheduler Started...")

	// Create a new scheduler manager
	// basically creating an instance of Manager to handle tasks
	// like in class we create objects from struct
	manager := scheduler.NewManager()

	// Add a one-time task
	manager.ScheduleOneTime("say-hello", func() {
		fmt.Println("Hello! One-time task executed.")
	}, 5*time.Second)

	// Add a recurring task
	taskID := manager.ScheduleRecurring("say-world", func() {
		fmt.Println("World! Recurring task executed at", time.Now())
	}, 3*time.Second)

	//stop repeating task after 10 seconds
	time.Sleep(10 * time.Second)
	manager.StopTask(taskID)

	// Keep the main function alive for a while to observe task executions
	time.Sleep(5 * time.Second)
	fmt.Println("Scheduler Stopped.")
}
