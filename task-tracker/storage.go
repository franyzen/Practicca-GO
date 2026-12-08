package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const fileName = "tasks.json"

func getFilePath() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("no se pudo obtener el directorio actual: %w", err)
	}
	return filepath.Join(dir, fileName), nil
}

func LoadTasks() ([]Task, error) {
	path, err := getFilePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if saveErr := SaveTasks([]Task{}); saveErr != nil {
				return nil, saveErr
			}
			return []Task{}, nil
		}
		return nil, fmt.Errorf("no se pudo leer '%s': %w", fileName, err)
	}

	if strings.TrimSpace(string(data)) == "" {
		return []Task{}, nil
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("el archivo '%s' tiene un JSON inválido; revísalo o elimínalo", fileName)
	}

	if tasks == nil {
		return []Task{}, nil
	}

	return tasks, nil
}

func SaveTasks(tasks []Task) error {
	path, err := getFilePath()
	if err != nil {
		return err
	}

	if tasks == nil {
		tasks = []Task{}
	}

	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("error al convertir las tareas a JSON: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("no se pudo guardar '%s': %w", fileName, err)
	}

	return nil
}
