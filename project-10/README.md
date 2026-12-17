# Практическая работа № 10. CRUD API: Gin, GORM и PostgreSQL

Курс «Бэкенд-разработка на языке Go».

## Окружение

- Операционная система: Windows.
- Версия Go: `go1.27.4 windows/386`.
- Редактор: Visual Studio Code.

Дополнительные инструменты и компоненты:
- Go 1.23 или новее.
- Gin `v1.10.1`.
- GORM `v1.31.2` и PostgreSQL-драйвер `v1.6.0`.
- PostgreSQL из практической работы № 6.

## Реализация

В проекте подготовлен HTTP API для проектов и задач с постоянным хранением в PostgreSQL. Реализованы GET, POST, PUT, DELETE, фильтры, проверка входных данных и обработка ошибок БД.

## Запуск PostgreSQL

Из корня репозитория:

```powershell
docker compose -f project-06/compose.yaml up -d
docker compose -f project-06/compose.yaml ps
```

Если таблицы ещё не созданы, выполните SQL-файлы `project-06/sql/01_schema.sql` и `02_seed.sql` в учебной базе `tasks_lab`. Не запускайте seed повторно без необходимости: он очищает учебные таблицы.

## Установка зависимостей и запуск

```powershell
go mod tidy
$env:TASKS_DSN='host=127.0.0.1 port=55432 user=student password=local_training_only dbname=tasks_lab sslmode=disable'
go run ./project-10/cmd/task-api
```

Используйте только локальную учебную БД. Не публикуйте реальные пароли и DSN.

## Маршруты

| Метод | Путь | Результат |
|---|---|---|
| GET | `/health` | Состояние HTTP-сервера |
| GET | `/api/v1/projects` | Список проектов |
| GET | `/api/v1/tasks` | Список задач |
| GET | `/api/v1/tasks?project_id=1&status=new` | Фильтр задач |
| GET | `/api/v1/tasks/:id` | Одна задача |
| POST | `/api/v1/tasks` | Создание задачи |
| PUT | `/api/v1/tasks/:id` | Полное изменение изменяемых полей |
| DELETE | `/api/v1/tasks/:id` | Удаление задачи |

## Примеры запросов

```powershell
curl.exe http://127.0.0.1:8080/api/v1/projects
curl.exe http://127.0.0.1:8080/api/v1/tasks
curl.exe -X POST http://127.0.0.1:8080/api/v1/tasks -H "Content-Type: application/json" -d '{"project_id":1,"title":"Сделать CRUD API","priority":2}'
curl.exe -X PUT http://127.0.0.1:8080/api/v1/tasks/1 -H "Content-Type: application/json" -d '{"title":"CRUD готов","status":"done","priority":3}'
curl.exe -X DELETE http://127.0.0.1:8080/api/v1/tasks/1
```

Подставляйте существующие ID из ответов API: идентификаторы не следует считать заранее известными.

## Особенности реализации

- схема БД создаётся в ПР № 6; `AutoMigrate` не используется;
- `ProjectID` связан с таблицей `projects` внешним ключом;
- входные DTO не позволяют клиенту назначать `id` и `created_at`;
- POST проверяет проект и создаёт задачу в транзакции;
- PUT изменяет только `title`, `status`, `priority`;
- DELETE возвращает `204` без тела, если запись найдена;
- SQL-запросы используют параметры, а не конкатенацию пользовательского ввода.

## Проверка

```powershell
gofmt -w ./project-10
go test ./project-10/...
go vet ./project-10/...
```

Для интеграционных проверок используйте отдельную базу `tasks_lab_test` и задайте `TASKS_TEST_DSN`. Не направляйте тесты на рабочую или основную учебную базу.
