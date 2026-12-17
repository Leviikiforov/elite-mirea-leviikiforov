# Практическая работа № 9. HTTP API на Gin: маршруты и валидация

Курс «Бэкенд-разработка на языке Go».

## Окружение

- Операционная система: Windows.
- Версия Go: `go1.27.4 windows/386`.
- Редактор: Visual Studio Code.

Дополнительные инструменты и компоненты:
- Go 1.23 или новее.
- Gin `v1.10.1`.
- PostgreSQL и Docker для этой работы не нужны.

## Реализация

В проекте реализован API задач на Gin. Данные хранятся в памяти; после перезапуска сервера список очищается.

| Метод | Путь | Результат |
|---|---|---|
| GET | `/health` | Проверка сервера |
| GET | `/api/v1/tasks` | Список задач |
| GET | `/api/v1/tasks?status=new` | Фильтр по статусу |
| GET | `/api/v1/tasks/:id` | Одна задача |
| POST | `/api/v1/tasks` | Создание задачи |

## Установка и запуск

Из корня репозитория:

```powershell
go mod tidy
go run ./project-09/cmd/task-gin
```

Сервер: `http://127.0.0.1:8080`.

## Примеры запросов

```powershell
curl.exe http://127.0.0.1:8080/health
curl.exe http://127.0.0.1:8080/api/v1/tasks
curl.exe "http://127.0.0.1:8080/api/v1/tasks?status=new"
curl.exe -X POST http://127.0.0.1:8080/api/v1/tasks -H "Content-Type: application/json" -d '{"title":"Изучить Gin","priority":2}'
curl.exe http://127.0.0.1:8080/api/v1/tasks/1
```

## Проверенные сценарии

Реализована проверка положительного ID, статуса `new/done`, непустого названия и приоритета 1–3. Некорректный JSON, неизвестные поля, неверный Content-Type и лишний JSON-документ отклоняются. Ошибки возвращаются в формате `{"error":"..."}`.

## Проверка

```powershell
gofmt -w ./project-09
go test ./project-09/...
go test -race ./project-09/...
go vet ./project-09/...
```
