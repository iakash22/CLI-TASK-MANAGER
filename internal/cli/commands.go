package cli

import (
	"cli-task-manager/internal/task"
	"fmt"
	"os"
	"strconv"
)

func Run() {
	// fmt.Println("Task Manager CLI Started")

	args := os.Args

	if len(args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("task-cli add \"Task name\"")
		return
	}

	command := args[1]

	switch command {
	case "add":
		if len(args) < 3 {
			fmt.Println("Please provide task title")
			return
		}

		title := args[2]

		err := task.AddTask(title)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		fmt.Println("Task added successfully")

	case "list":
		err := task.ListTask()

		if err != nil {
			fmt.Println("Error:", err)
		}

	case "done":
		if len(args) < 3 {
			fmt.Println("Please provide task ID")
			return
		}

		id, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}

		err = task.MarkDone(id)

		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}

		fmt.Println("Task marked as done")

	case "delete":
		if len(args) < 3 {
			fmt.Println("Please provide task ID")
			return
		}

		id, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}

		err = task.DeleteTask(id)

		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}

		fmt.Println("Task deleted successfully")

	default:
		fmt.Println("Unknown command")
	}

}
