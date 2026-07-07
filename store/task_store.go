package store

import "stability-test-task-api/models"

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

func GetAllTasks() []models.Task {
	return Tasks
}

func GetTaskByID(id int) *models.Task {
	for i := range Tasks {
		if Tasks[i].ID == id {
			return &Tasks[i]
		}
	}
	return nil
}

func AddTask(task models.Task) {
	if task.ID <= 0 {
		task.ID = nextTaskID()
	}
	Tasks = append(Tasks, task)
}

func nextTaskID() int {
	highestID := 0
	for _, task := range Tasks {
		if task.ID > highestID {
			highestID = task.ID
		}
	}
	return highestID + 1
}

func DeleteTask(id int) bool {
	for i, task := range Tasks {
		if task.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}
	return false
}
