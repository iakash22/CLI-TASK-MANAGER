package task

import "fmt"

func AddTask(title string) error {
	tasks, err := LoadTasks()
	if err != nil {
		return err
	}

	fmt.Println("All Tasks : ", tasks)

	id := 1
	if len(tasks) > 0 {
		id = tasks[len(tasks)-1].ID + 1
	}

	newTask := Task{
		ID:    id,
		Title: title,
		Done:  false,
	}

	tasks = append(tasks, newTask)

	return SaveTasks(tasks)
}

func ListTask() error {

	tasks, err := LoadTasks()

	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return nil
	}

	for _, t := range tasks {
		status := "❌"

		if t.Done {
			status = "✅"
		}

		fmt.Printf("%d. %s %s\n", t.ID, t.Title, status)
	}

	return nil
}

func MarkDone(id int) error {
	tasks, err := LoadTasks()

	if err != nil {
		return err
	}

	found := false

	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Done = true
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("task with ID %d not found", id)
	}

	return SaveTasks(tasks)
}

func DeleteTask(id int) error {
	tasks, err := LoadTasks()

	if err != nil {
		return err
	}

	index := -1

	for i, t := range tasks {
		if t.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		return fmt.Errorf("task with ID %d not found", id)
	}

	tasks = append(tasks[:index], tasks[index+1:]...)

	return SaveTasks(tasks)
}
