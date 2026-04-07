package store

import (
	"stability-test-task-api/models"
	"sync"
)

var (
	Tasks = []models.Task{
		{ID: 1, Title: "Learn Go", Done: false},
		{ID: 2, Title: "Build API", Done: false},
	}
	mu sync.RWMutex
)

func GetAllTasks() []models.Task {
	mu.RLock()
	defer mu.RUnlock()
	tasksCopy := make([]models.Task, len(Tasks))
	copy(tasksCopy, Tasks)
	return tasksCopy
}

func GetTaskByID(id int) *models.Task {
	mu.RLock()
	defer mu.RUnlock()
	for i := range Tasks {
		if Tasks[i].ID == id {
			taskCopy := Tasks[i]
			return &taskCopy
		}
	}
	return nil
}

func AddTask(task models.Task) models.Task {
	mu.Lock()
	defer mu.Unlock()

	maxID := 0
	for _, t := range Tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}

	newTask := models.Task{
		ID:    maxID + 1,
		Title: task.Title,
		Done:  task.Done,
	}
	Tasks = append(Tasks, newTask)
	return newTask
}

func UpdateTask(id int, updated models.Task) *models.Task {
	mu.Lock()
	defer mu.Unlock()

	for i := range Tasks {
		if Tasks[i].ID == id {
			Tasks[i].Title = updated.Title
			Tasks[i].Done = updated.Done
			taskCopy := Tasks[i]
			return &taskCopy
		}
	}
	return nil
}

func DeleteTask(id int) bool {
	mu.Lock()
	defer mu.Unlock()

	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}
	return false
}

