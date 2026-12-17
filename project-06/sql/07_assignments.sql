-- 1. Вывести все незавершённые задачи выбранного проекта («Учебный бэкенд»),
-- отсортированные по приоритету от 3 к 1, при равенстве — по ID.
SELECT t.id, t.title, t.status, t.priority
FROM tasks AS t
JOIN projects AS p ON p.id = t.project_id
WHERE p.name = 'Учебный бэкенд' AND t.status = 'new'
ORDER BY t.priority DESC, t.id ASC;

-- 2. Добавить третий проект «Аналитика» без задач.
INSERT INTO projects (name) VALUES ('Аналитика');

-- 3. Вывести название каждого проекта и число его задач, включая проекты с 0 задач.
SELECT p.name AS project_name, COUNT(t.id) AS tasks_count
FROM projects AS p
LEFT JOIN tasks AS t ON t.project_id = p.id
GROUP BY p.id, p.name
ORDER BY p.id;

-- 4. Обновить задачу по ID (надёжнее, чем по заголовку, так как title не UNIQUE).
UPDATE tasks
SET status = 'done'
WHERE id = 1
RETURNING id, title, status;

-- 5. Дополнительно: проверка транзакции с откатом (ROLLBACK).
SELECT COUNT(*) AS tasks_before_rollback FROM tasks;

BEGIN;
INSERT INTO tasks (project_id, title, priority)
SELECT id, 'Тестовая задача для отката', 1
FROM projects WHERE name = 'Аналитика';
ROLLBACK;

SELECT COUNT(*) AS tasks_after_rollback FROM tasks;
