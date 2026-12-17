# Практическая работа № 7. PostgreSQL из Go с помощью GORM

Курс «Бэкенд-разработка на языке Go».

## Окружение

- Операционная система: Windows.
- Версия Go: `go1.27.4 windows/386`.
- Редактор: Visual Studio Code.

Дополнительные инструменты и компоненты:
- PostgreSQL из практической работы № 6.
- ORM: GORM.
- Для базы данных используется Docker Compose.

## Выполнено

Консольное Go-приложение подключено к PostgreSQL с помощью GORM.

Реализованы:
- модели `Project` и `Task`;
- получение списка проектов и задач;
- получение задачи по ID;
- фильтрация задач по проекту;
- создание задачи с проверкой названия, приоритета и существования проекта;
- изменение статуса задачи;
- удаление задачи;
- обработка ошибок и проверка количества затронутых строк.

## Запуск базы данных и приложения

### 1. Запуск PostgreSQL

Из корня репозитория:

```bash
docker compose -f project-06/compose.yaml up -d
docker compose -f project-06/compose.yaml ps
```

### 2. Настройка подключения

Переменная `TASKS_DSN` содержит параметры подключения к учебной базе данных.

Для Linux/macOS:

```bash
export TASKS_DSN='host=127.0.0.1 port=55432 user=student password=local_training_only dbname=tasks_lab sslmode=disable'
```

Для Windows PowerShell:

```powershell
$env:TASKS_DSN='host=127.0.0.1 port=55432 user=student password=local_training_only dbname=tasks_lab sslmode=disable'
```

### 3. Запуск команд

Команды выполняются из корня репозитория:

```bash
go run ./project-07/cmd/task-db projects
go run ./project-07/cmd/task-db list
```

Доступные команды приложения:

```text
projects
list
get <task_id>
by-project <project_id>
create <project_id> <title> <priority>
complete <task_id>
delete <task_id>
```

## Модели и операции репозитория

Исходный код:
- [`cmd/task-db/main.go`](cmd/task-db/main.go) — обработка команд CLI;
- [`cmd/task-db/model.go`](cmd/task-db/model.go) — модели и проверка новых задач;
- [`cmd/task-db/repository.go`](cmd/task-db/repository.go) — операции с базой данных.

Для связи задачи с проектом используется поле `ProjectID`. При выводе задач связанный проект предварительно загружается через `Preload("Project")`.

Автоматическая миграция схемы не используется: структура таблиц создаётся в практической работе № 6, чтобы сохранить заданные SQL-ограничения.

## Примеры работы CLI-команд

```text
go run ./project-07/cmd/task-db projects
1 | Учебный бэкенд
2 | Мобильный клиент
```

Создание задачи:

```text
go run ./project-07/cmd/task-db create 1 "Сделать тест в СДО" 3
6 | проект 1 (Учебный бэкенд) | Сделать тест в СДО | статус=new | приоритет=3
```

Получение списка:

```text
go run ./project-07/cmd/task-db list
```

Проверка некорректного приоритета:

```text
go run ./project-07/cmd/task-db create 1 "Сделать тест в СДО" 9
ошибка: название должно быть непустым, приоритет от 1 до 3
```

## Проверка

```bash
go test ./project-07/cmd/task-db
go vet ./project-07/cmd/task-db
```

Интеграционный тест репозитория использует отдельную тестовую базу данных через переменную `TASKS_TEST_DSN`. Если переменная не задана, этот тест пропускается; тесты валидации и ID выполняются отдельно.
