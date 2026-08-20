package handler

import "todo-api/internal/service"

type Handler struct {
	todoSvc *service.TodoService
}

func NewHandler(todoSvc *service.TodoService) *Handler {
	return &Handler{todoSvc: todoSvc}
}
