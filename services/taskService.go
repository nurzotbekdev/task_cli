package services

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"task_cli/config"
	"task_cli/models"
	"task_cli/schemas"
)

type TaskService struct{}

func NewTaskService() *TaskService {
	return &TaskService{}
}

var (
	ErrTaskNotFound    = errors.New("Task not found")
	ErrTaskAlreadyDone = errors.New("Already done")
	ErrNothingUpdate   = errors.New("Nothing to update")
)

func (s *TaskService) Add(title, priority string) error {
	task := models.Task{
		Title:    title,
		Status:   "pending",
		Priority: priority,
	}

	return config.DB.Create(&task).Error
}

func (s *TaskService) List(status string, all bool) ([]schemas.TaskResponse, error) {
	var tasks []models.Task
	query := config.DB

	if !all && status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Find(&tasks).Error; err != nil {
		return nil, err
	}

	var response []schemas.TaskResponse
	for _, t := range tasks {
		response = append(response, schemas.TaskResponse{
			ID:        t.ID,
			Title:     t.Title,
			Status:    t.Status,
			Priority:  t.Priority,
			CreatedAt: t.CreatedAt,
		})
	}

	return response, nil
}

func (s *TaskService) Done(Id uint) error {
	var task models.Task
	if err := config.DB.First(&task, Id).Error; err != nil {
		return ErrTaskNotFound
	}

	if task.Status == "done" {
		return ErrTaskAlreadyDone
	}

	return config.DB.Model(&task).Update("status", "done").Error
}

func (s *TaskService) Update(Id uint, title, status, priority string) error {
	var task models.Task
	if err := config.DB.First(&task, Id).Error; err != nil {
		return ErrTaskNotFound
	}

	update := map[string]interface{}{}
	if strings.TrimSpace(title) != "" {
		update["title"] = title
	}
	if strings.TrimSpace(status) != "" {
		update["status"] = status
	}
	if strings.TrimSpace(priority) != "" {
		update["priority"] = priority
	}

	if len(update) == 0 {
		return ErrNothingUpdate
	}

	return config.DB.Model(&task).Updates(update).Error
}

func (s *TaskService) Search(title, status, priority string) ([]schemas.TaskResponse, error) {
	var tasks []models.Task
	query := config.DB
	if title != "" {
		query = query.Where("title LIKE ?", "%"+title+"%")
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if priority != "" {
		query = query.Where("priority = ?", priority)
	}

	err := query.Find(&tasks).Error
	if err != nil {
		return nil, err
	}

	var response []schemas.TaskResponse
	for _, t := range tasks {
		response = append(response, schemas.TaskResponse{
			ID:        t.ID,
			Title:     t.Title,
			Status:    t.Status,
			Priority:  t.Priority,
			CreatedAt: t.CreatedAt,
		})
	}

	return response, nil
}

func (s *TaskService) Stats(status, priority string) (int64, error) {
	var count int64
	query := config.DB.Model(&models.Task{})

	if status != "" {
		query = query.Where("status = ?", status)
	}
	if priority != "" {
		query = query.Where("priority = ?", priority)
	}

	if err := query.Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

func (s *TaskService) FullStats() (*schemas.StatsResponse, error) {
	var stats schemas.StatsResponse

	config.DB.Model(&models.Task{}).
		Count(&stats.TotalTasks)

	config.DB.Model(&models.Task{}).Where("status = ?", "done").
		Count(&stats.DoneTasks)

	config.DB.Model(&models.Task{}).Where("status = ?", "pending").
		Count(&stats.PendingTasks)

	config.DB.Model(&models.Task{}).Where("priority = ?", "high").
		Count(&stats.HighPriority)

	config.DB.Model(&models.Task{}).Where("priority = ?", "medium").
		Count(&stats.MediumPriority)

	config.DB.Model(&models.Task{}).Where("priority = ?", "low").
		Count(&stats.LowPriority)

	return &stats, nil
}

func (s *TaskService) Delete(Id uint) error {
	var task models.Task
	if err := config.DB.First(&task, Id).Error; err != nil {
		return ErrTaskNotFound
	}

	return config.DB.Delete(&task).Error
}

func (s *TaskService) Export(filePath string) error {
	var tasks []models.Task
	if err := config.DB.Find(&tasks).Error; err != nil {
		return err
	}

	var response []schemas.TaskExport
	for _, t := range tasks {
		response = append(response, schemas.TaskExport{
			ID:        t.ID,
			Title:     t.Title,
			Status:    t.Status,
			Priority:  t.Priority,
			CreatedAt: schemas.PrettyTime(t.CreatedAt),
		})
	}

	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(response)
}

func (s *TaskService) Import(filePath string) error {
	var tasks []models.Task

	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&tasks); err != nil {
		return err
	}

	for _, t := range tasks {
		if t.Title == "" {
			continue
		}

		newTask := models.Task{
			Title:    t.Title,
			Status:   t.Status,
			Priority: t.Priority,
		}

		if !t.CreatedAt.IsZero() {
			newTask.CreatedAt = t.CreatedAt
		}

		if err := config.DB.Create(&newTask).Error; err != nil {
			return err
		}
	}

	return nil
}
