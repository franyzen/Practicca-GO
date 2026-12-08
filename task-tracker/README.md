Crear archivo MOD:

go mod init task-cli

#Para commpilar:

go build -o task-cli.exe .

Ejecutar sin compilar:

go run main.go storage.go task.go add "Mi primera tarea"
go run main.go storage.go task.go list

# 1. Agregar tareas (crea tasks.json automáticamente en la carpeta actual)
.\task-cli.exe add "Practicar structs en Go"
.\task-cli.exe add "Subir entrega a GitHub"
.\task-cli.exe add "Revisar manejo de errores"

# 2. Actualizar una tarea
.\task-cli.exe update 1 "Practicar structs e interfaces en Go"

# 3. Cambiar estados
.\task-cli.exe mark-in-progress 2
.\task-cli.exe mark-done 1

# 4. Listar todas y por filtro
.\task-cli.exe list
.\task-cli.exe list done
.\task-cli.exe list todo
.\task-cli.exe list in-progress

# 5. Eliminar una tarea
.\task-cli.exe delete 3