package services

import (
	"task-manager/backend/internal/models"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type TaskService interface {
	CreateTask(db *gorm.DB, task *models.Task) error
	UpdateTask(db *gorm.DB, taskID uuid.UUID, updates map[string]interface{}) error
	DeleteTask(db *gorm.DB, taskID uuid.UUID) error
	GetTaskByID(db *gorm.DB, taskID uuid.UUID) (*models.Task, error)
	GetTasksByUser(db *gorm.DB, userID uuid.UUID) ([]models.Task, error)
	GetTasks(db *gorm.DB) ([]models.Task, error)
}
type TaskServiceImpl struct {
}

func NewTaskService() *TaskServiceImpl {
	return &TaskServiceImpl{}
}

func (s *TaskServiceImpl) CreateTask(db *gorm.DB, task *models.Task) error {
	task.ID = uuid.Must(uuid.NewV4())
	return db.Create(task).Error
}

func (s *TaskServiceImpl) UpdateTask(db *gorm.DB, taskID uuid.UUID, updates map[string]interface{}) error {
	return db.Model(&models.Task{}).Where("id = ?", taskID).Updates(updates).Error
}

func (s *TaskServiceImpl) DeleteTask(db *gorm.DB, taskID uuid.UUID) error {
	return db.Delete(&models.Task{}, "id = ?", taskID).Error
}

func (s *TaskServiceImpl) GetTaskByID(db *gorm.DB, taskID uuid.UUID) (*models.Task, error) {
	var task models.Task
	err := db.Where("id = ?", taskID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (s *TaskServiceImpl) GetTasksByUser(db *gorm.DB, userID uuid.UUID) ([]models.Task, error) {
	var tasks []models.Task
	err := db.Where("user_id = ?", userID).Find(&tasks).Error
	return tasks, err
}

func (s *TaskServiceImpl) GetTasks(db *gorm.DB) ([]models.Task, error) {
	var tasks []models.Task
	err := db.Find(&tasks).Error
	return tasks, err
}
