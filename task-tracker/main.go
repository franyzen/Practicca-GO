package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const helpText = `Uso: task-cli [comando] [argumentos]

Comandos disponibles:
  add "descripción"              Agrega una nueva tarea
  update [id] "descripción"      Actualiza la descripción de una tarea
  delete [id]                    Elimina una tarea
  mark-in-progress [id]          Marca una tarea como en progreso
  mark-done [id]                 Marca una tarea como realizada
  list                           Lista todas las tareas
  list [todo|in-progress|done]   Lista tareas filtradas por estado`

func parseID(raw string) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("el ID '%s' no es válido; debe ser un número entero", raw)
	}
	if id <= 0 {
		return 0, fmt.Errorf("el ID debe ser un número entero positivo")
	}
	return id, nil
}

func printTasks(tasks []Task) {
	if len(tasks) == 0 {
		fmt.Println("No hay tareas para mostrar.")
		return
	}

	fmt.Printf("%-4s | %-12s | %-30s | %s\n", "ID", "ESTADO", "DESCRIPCIÓN", "ACTUALIZADA")
	fmt.Println(strings.Repeat("-", 82))
	for _, t := range tasks {
		fmt.Printf("%-4d | %-12s | %-30s | %s\n", t.ID, t.Status, t.Description, t.UpdatedAt)
	}
}

func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println(helpText)
		return
	}

	command := strings.ToLower(args[0])

	switch command {
	case "help", "-h", "--help":
		fmt.Println(helpText)

	case "add":
		if len(args) < 2 {
			exitWithError(fmt.Errorf(`uso correcto: add "descripción de la tarea"`))
		}
		description := strings.Join(args[1:], " ")
		task, err := AddTask(description)
		if err != nil {
			exitWithError(err)
		}
		fmt.Printf("Tarea agregada con éxito (ID: %d).\n", task.ID)

	case "update":
		if len(args) < 3 {
			exitWithError(fmt.Errorf(`uso correcto: update [id] "nueva descripción"`))
		}
		id, err := parseID(args[1])
		if err != nil {
			exitWithError(err)
		}
		description := strings.Join(args[2:], " ")
		task, err := UpdateTask(id, description)
		if err != nil {
			exitWithError(err)
		}
		fmt.Printf("Tarea %d actualizada con éxito.\n", task.ID)

	case "delete":
		if len(args) != 2 {
			exitWithError(fmt.Errorf("uso correcto: delete [id]"))
		}
		id, err := parseID(args[1])
		if err != nil {
			exitWithError(err)
		}
		task, err := DeleteTask(id)
		if err != nil {
			exitWithError(err)
		}
		fmt.Printf("Tarea %d eliminada con éxito.\n", task.ID)

	case "mark-in-progress":
		if len(args) != 2 {
			exitWithError(fmt.Errorf("uso correcto: mark-in-progress [id]"))
		}
		id, err := parseID(args[1])
		if err != nil {
			exitWithError(err)
		}
		task, err := MarkTask(id, StatusInProgress)
		if err != nil {
			exitWithError(err)
		}
		fmt.Printf("Tarea %d marcada como 'in-progress'.\n", task.ID)

	case "mark-done":
		if len(args) != 2 {
			exitWithError(fmt.Errorf("uso correcto: mark-done [id]"))
		}
		id, err := parseID(args[1])
		if err != nil {
			exitWithError(err)
		}
		task, err := MarkTask(id, StatusDone)
		if err != nil {
			exitWithError(err)
		}
		fmt.Printf("Tarea %d marcada como 'done'.\n", task.ID)

	case "list":
		if len(args) > 2 {
			exitWithError(fmt.Errorf("uso correcto: list [todo|in-progress|done]"))
		}
		filter := ""
		if len(args) == 2 {
			filter = strings.ToLower(args[1])
		}
		tasks, err := ListTasks(filter)
		if err != nil {
			exitWithError(err)
		}
		printTasks(tasks)

	default:
		fmt.Fprintf(os.Stderr, "Error: comando desconocido '%s'.\n\n%s\n", command, helpText)
		os.Exit(1)
	}
}
