package main

import (
	"errors"
	"strings"
	"time"
)

const (
	StatusTodo       = "todo"
	StatusInProgress = "in-progress"
	StatusDone       = "done"
)

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func nowISO() string {
	return time.Now().Format(time.RFC3339)
}

func isValidStatus(status string) bool {
	return status == StatusTodo || status == StatusInProgress || status == StatusDone
}

func nextID(tasks []Task) int {
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}

func findTaskIndex(tasks []Task, id int) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func AddTask(description string) (Task, error) {
	cleanDesc := strings.TrimSpace(description)
	if cleanDesc == "" {
		return Task{}, errors.New("la descripción de la tarea no puede estar vacía")
	}

	tasks, err := LoadTasks()
	if err != nil {
		return Task{}, err
	}

	now := nowISO()
	newTask := Task{
		ID:          nextID(tasks),
		Description: cleanDesc,
		Status:      StatusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tasks = append(tasks, newTask)
	if err := SaveTasks(tasks); err != nil {
		return Task{}, err
	}

	return newTask, nil
}

func UpdateTask(id int, description string) (Task, error) {
	cleanDesc := strings.TrimSpace(description)
	if cleanDesc == "" {
		return Task{}, errors.New("la nueva descripción no puede estar vacía")
	}

	tasks, err := LoadTasks()
	if err != nil {
		return Task{}, err
	}

	idx := findTaskIndex(tasks, id)
	if idx == -1 {
		return Task{}, errors.New("no se encontró una tarea con ese ID")
	}

	tasks[idx].Description = cleanDesc
	tasks[idx].UpdatedAt = nowISO()

	if err := SaveTasks(tasks); err != nil {
		return Task{}, err
	}

	return tasks[idx], nil
}

func DeleteTask(id int) (Task, error) {
	tasks, err := LoadTasks()
	if err != nil {
		return Task{}, err
	}

	idx := findTaskIndex(tasks, id)
	if idx == -1 {
		return Task{}, errors.New("no se encontró una tarea con ese ID")
	}

	removed := tasks[idx]
	tasks = append(tasks[:idx], tasks[idx+1:]...)

	if err := SaveTasks(tasks); err != nil {
		return Task{}, err
	}

	return removed, nil
}

func MarkTask(id int, status string) (Task, error) {
	if !isValidStatus(status) {
		return Task{}, errors.New("estado inválido; usa: todo, in-progress o done")
	}

	tasks, err := LoadTasks()
	if err != nil {
		return Task{}, err
	}

	idx := findTaskIndex(tasks, id)
	if idx == -1 {
		return Task{}, errors.New("no se encontró una tarea con ese ID")
	}

	tasks[idx].Status = status
	tasks[idx].UpdatedAt = nowISO()

	if err := SaveTasks(tasks); err != nil {
		return Task{}, err
	}

	return tasks[idx], nil
}

func ListTasks(statusFilter string) ([]Task, error) {
	if statusFilter != "" && !isValidStatus(statusFilter) {
		return nil, errors.New("filtro inválido; usa: todo, in-progress o done")
	}

	tasks, err := LoadTasks()
	if err != nil {
		return nil, err
	}

	if statusFilter == "" {
		return tasks, nil
	}

	filtered := make([]Task, 0)
	for _, t := range tasks {
		if t.Status == statusFilter {
			filtered = append(filtered, t)
		}
	}
	return filtered, nil
}
