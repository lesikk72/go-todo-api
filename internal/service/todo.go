package service

import (
	"todo-api/internal/model"
	"todo-api/internal/repository"
)

type TodoService struct {
	repo *repository.TodoRepository
}

func NewTodoService(repo *repository.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) Create(req *model.CreateTodoRequest) (*model.Todo, error) {
	todo := &model.Todo{
		Title:       req.Title,
		Description: req.Description,
	}
	if err := s.repo.Create(todo); err != nil {
		return nil, err
	}
	return todo, nil
}

func (s *TodoService) GetAll() ([]model.Todo, error) {
	return s.repo.GetAll()
}

func (s *TodoService) GetByID(id int64) (*model.Todo, error) {
	return s.repo.GetByID(id)
}

func (s *TodoService) Update(id int64, req *model.UpdateTodoRequest) error {
	return s.repo.Update(id, req)
}

func (s *TodoService) Delete(id int64) error {
	return s.repo.Delete(id)
}
