package repository

import (
	"errors"
	"sync"
	"time"

	"github.com/RakhimovAns/task/internal/model"
)

type InMemoryTaskRepo struct {
	mu    sync.RWMutex
	seq   int64
	tasks map[int64]*model.Task
}

func NewInMemoryTaskRepo() *InMemoryTaskRepo {
	return &InMemoryTaskRepo{tasks: make(map[int64]*model.Task)}
}

func (r *InMemoryTaskRepo) Create(t *model.Task) (*model.Task, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.seq++

	now := time.Now()
	t.ID = r.seq
	if t.Status == "" {
		t.Status = model.StatusTodo
	}

	t.CreatedAt = now
	t.UpdatedAt = now
	r.tasks[t.ID] = t

	return t, nil
}

func (r *InMemoryTaskRepo) GetByID(id int64) (*model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if t, ok := r.tasks[id]; ok {
		copy := *t
		return &copy, nil
	}

	return nil, errors.New("not found")
}

func (r *InMemoryTaskRepo) List(status *model.Status) ([]model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]model.Task, 0, len(r.tasks))

	for _, t := range r.tasks {
		if status != nil && t.Status != *status {
			continue
		}
		res = append(res, *t)
	}

	return res, nil
}
