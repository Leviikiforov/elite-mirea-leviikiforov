# Практическая работа № 6. PostgreSQL, SQL и связанные таблицы

Курс «Бэкенд-разработка на языке Go».

## Окружение

- Операционная система: Windows.
- Версия Go: `go1.27.4 windows/386`.
- Редактор: Visual Studio Code.

Дополнительные инструменты и компоненты:
- PostgreSQL 17.
- Docker Compose.
- SQL-клиент `psql`.

## Выполнено

Подготовлена учебная база данных `tasks_lab` в PostgreSQL. В схеме используются две связанные таблицы: `projects` и `tasks`.

В работе предусмотрены:
- создание таблиц и ограничений целостности;
- заполнение таблиц начальными данными;
- выборка данных с помощью SQL-запросов;
- изменение и удаление записей;
- проверка ограничений;
- дополнительные запросы в отдельном SQL-файле.

## Структура файлов

- [`sql/01_schema.sql`](sql/01_schema.sql) — создание схемы и таблиц;
- [`sql/02_seed.sql`](sql/02_seed.sql) — заполнение начальными данными;
- [`sql/03_select.sql`](sql/03_select.sql) — запросы на выборку;
- [`sql/04_mutations.sql`](sql/04_mutations.sql) — изменение данных;
- [`sql/05_verify.sql`](sql/05_verify.sql) — проверочные запросы;
- [`sql/06_assert_constraints.sql`](sql/06_assert_constraints.sql) — проверки ограничений;
- [`sql/07_assignments.sql`](sql/07_assignments.sql) — самостоятельные задания.

## Запуск базы данных

Команды выполняются из каталога `project-06`.

Сначала запускается контейнер PostgreSQL:

```bash
docker compose up -d
docker compose ps
```

Затем SQL-файлы выполняются последовательно:

```bash
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/01_schema.sql
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/02_seed.sql
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/03_select.sql
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/04_mutations.sql
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/05_verify.sql
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/06_assert_constraints.sql
```

Для самостоятельных заданий:

```bash
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/02_seed.sql
docker compose exec -T db psql -X -v ON_ERROR_STOP=1 -U student -d tasks_lab -f /work/sql/07_assignments.sql
```

## Структура базы данных

Связь между таблицами — один-ко-многим: один проект может содержать несколько задач, а каждая задача относится к одному проекту.

**Таблица `projects`:**
- `id` — первичный ключ;
- `name` — уникальное непустое название;
- `created_at` — дата и время создания.

**Таблица `tasks`:**
- `id` — первичный ключ;
- `project_id` — внешний ключ на `projects(id)`;
- `title` — непустое название задачи;
- `status` — статус задачи (`new` или `done`);
- `priority` — приоритет от 1 до 3;
- `created_at` — дата и время создания.

Внешний ключ использует ограничение `ON DELETE RESTRICT`.

## Примеры запросов

### Получение задач вместе с названиями проектов

Для объединения таблиц используется `JOIN`.

```text
 id |       title       |   project_name   | status | priority
----+-------------------+------------------+--------+---------
  4 | Настроить Flutter | Мобильный клиент | done   |       2
  1 | Изучить Go        | Учебный бэкенд   | new    |       2
  2 | Написать API      | Учебный бэкенд   | new    |       3
  3 | Временная задача  | Учебный бэкенд   | new    |       1
```

### Подсчёт задач по проектам

`LEFT JOIN` позволяет вывести проекты, у которых пока нет задач. При подсчёте используется `COUNT(t.id)`:

```text
   project_name   | tasks_count
------------------+------------
 Учебный бэкенд   |           3
 Мобильный клиент |           1
 Аналитика        |           0
```

## Ответы на теоретические вопросы

- `LEFT JOIN` сохраняет строки левой таблицы, даже если соответствующей записи в правой таблице нет. В таком случае столбцы правой таблицы содержат `NULL`.
- `COUNT(t.id)` считает только ненулевые значения, поэтому для проекта без задач результат равен нулю.
- Обновление записи по первичному ключу `id` надёжнее обновления по `title`, поскольку названия задач не обязаны быть уникальными.
- По сравнению с хранением данных в JSON PostgreSQL предоставляет ограничения целостности, транзакции, связи между таблицами и возможности сложных запросов.
