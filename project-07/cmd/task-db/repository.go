package main

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// TODO: список проектов, сортировка по ID (Find).
func listProjects(ctx context.Context, db *gorm.DB) ([]Project, error) {
	var projects []Project
	err := db.WithContext(ctx).Order("id ASC").Find(&projects).Error
	if err != nil {
		return nil, fmt.Errorf("получение проектов: %w", err)
	}
	return projects, nil
}

// TODO: список задач с предварительной загрузкой Project (Preload).
func listTasks(ctx context.Context, db *gorm.DB) ([]Task, error) {
	var tasks []Task
	err := db.WithContext(ctx).Preload("Project").Order("id ASC").Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("получение задач: %w", err)
	}
	return tasks, nil
}

// TODO: фильтр project_id и сортировка; самостоятельная часть.
func listProjectTasks(ctx context.Context, db *gorm.DB, id int64) ([]Task, error) {
	var tasks []Task
	err := db.WithContext(ctx).
		Where("project_id = ?", id).
		Preload("Project").
		Order("id ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("получение задач проекта: %w", err)
	}
	return tasks, nil
}

// TODO: поиск задачи по ID, отдельно обрабатывать ErrRecordNotFound.
func getTask(ctx context.Context, db *gorm.DB, id int64) (Task, error) {
	var task Task
	err := db.WithContext(ctx).
		Where("id = ?", id).
		Preload("Project").
		First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("задача %d не найдена: %w", id, err)
		}
		return Task{}, fmt.Errorf("получение задачи: %w", err)
	}
	return task, nil
}

// TODO: validateNewTask, проверка существования Project, Create.
func createTask(ctx context.Context, db *gorm.DB, projectID int64, title string, priority int16) (Task, error) {
	cleanTitle, err := validateNewTask(title, priority)
	if err != nil {
		return Task{}, err
	}
	var project Project
	if err := db.WithContext(ctx).First(&project, projectID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Task{}, fmt.Errorf("проект %d не найден: %w", projectID, err)
		}
		return Task{}, fmt.Errorf("проверка проекта: %w", err)
	}
	task := Task{
		ProjectID: projectID,
		Title:     cleanTitle,
		Status:    "new",
		Priority:  priority,
	}
	if err := db.WithContext(ctx).Create(&task).Error; err != nil {
		return Task{}, fmt.Errorf("создание задачи: %w", err)
	}
	task.Project = project
	return task, nil
}

// TODO: Update("status","done"), проверка RowsAffected.
func completeTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).Model(&Task{}).
		Where("id = ?", id).
		Update("status", "done")
	if result.Error != nil {
		return fmt.Errorf("обновление задачи: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("задача %d не найдена", id)
	}
	return nil

}

// TODO: Delete, проверка RowsAffected; самостоятельная часть.
func deleteTask(ctx context.Context, db *gorm.DB, id int64) error {
	result := db.WithContext(ctx).Where("id = ?", id).Delete(&Task{})
	if result.Error != nil {
		return fmt.Errorf("удаление задачи: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("задача %d не найдена", id)
	}
	return nil
}
