package service

import (
	"github.com/RakhimovAns/task/internal/logging"
	"github.com/RakhimovAns/task/internal/model"
)

type TaskRepository interface {
	Create(t *model.Task) (*model.Task, error)
	GetByID(id int64) (*model.Task, error)
	List(status *model.Status) ([]model.Task, error)
}

type TaskService struct {
	repo   TaskRepository
	logger *logging.AsyncLogger
}

func NewTaskService(repo TaskRepository, logger *logging.AsyncLogger) *TaskService {
	return &TaskService{repo: repo, logger: logger}
}

func (s *TaskService) Create(t *model.Task) (*model.Task, error) {
	if err := t.Validate(); err != nil {
		return nil, err
	}

	created, err := s.repo.Create(t)
	if err == nil {
		s.logger.Info("task.create", map[string]any{"id": created.ID, "title": created.Title})
	}

	return created, err
}

func (s *TaskService) GetByID(id int64) (*model.Task, error) {
	res, err := s.repo.GetByID(id)
	if err == nil {
		s.logger.Info("task.get", map[string]any{"id": id})
	}

	return res, err
}

func (s *TaskService) List(status *model.Status) ([]model.Task, error) {
	res, err := s.repo.List(status)
	if err == nil {
		st := ""
		if status != nil {
			st = string(*status)
		}

		s.logger.Info("task.list", map[string]any{"status": st, "count": len(res)})
	}

	return res, err
}
