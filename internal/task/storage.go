package task

import (
	"encoding/json"
	"os"
)

const filepath = "data/task.json"

func LoadTasks() ([]Task, error) {

	file, err := os.ReadFile(filepath)

	// fmt.Println("Check Json file : ", file)

	if err != nil {
		return nil, err
	}

	var tasks []Task

	err = json.Unmarshal(file, &tasks)

	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func SaveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")

	if err != nil {
		return err
	}

	return os.WriteFile(filepath, data, 0644)
}
