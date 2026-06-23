Создание планировщика задач 

Веб-сервер на Go для управления списком задач. 
Позволяет добавлять, редактировать, удалять задачи и отмечать их выполненными. Поддерживает периодические задачи с правилами повтора (ежедневно, ежегодно). Фронтенд находится в папке `web` и работает в браузере.

Задания со звёздочкой

- Поиск задач по подстроке и дате через параметр `?search=` в `GET /api/tasks`
- Docker-образ (Dockerfile прилагается)

Запуск локально

Требования: Go 1.21+

bash
go run .

Для запуска откройте в браузере: http://localhost:7540

Пример файла .env:
TODO_PORT=8080
TODO_DBFILE=/data/tasks.db

Запуск тестов

Для настройки тестов в файле tests/settings.go:
Search = false — тесты поиска отключены (по умолчанию)
Search = true — включить тесты поиска по строке и дате
go test ./tests

Запуск отдельных тестов:

go test -run ^TestNextDate$ ./tests
go test -run ^TestTasks$ ./tests
go test -run ^TestTask$ ./tests
go test -run ^TestEditTask$ ./tests
go test -run ^TestDone$ ./tests
go test -run ^TestDelTask$ ./tests

Сборка и запуск через Docker
docker build -t todo-server .

Запуск контейнера
docker run -p 7540:7540 todo-server
Откройте в браузере: http://localhost:7540
