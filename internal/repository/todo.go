package repository

import (
	"database/sql"
	"fmt"
	"time"

	"todo-api/internal/model"
)

type TodoRepository struct {
	db *sql.DB
}

func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{db: db}
}

func (r *TodoRepository) Create(todo *model.Todo) error {
	query := `INSERT INTO todos (title, description, status, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5) RETURNING id`
	now := time.Now()
	todo.CreatedAt = now
	todo.UpdatedAt = now
	todo.Status = "pending"
	return r.db.QueryRow(query, todo.Title, todo.Description, todo.Status, todo.CreatedAt, todo.UpdatedAt).Scan(&todo.ID)
}

func (r *TodoRepository) GetAll() ([]model.Todo, error) {
	rows, err := r.db.Query(`SELECT id, title, description, status, created_at, updated_at FROM todos ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []model.Todo
	for rows.Next() {
		var t model.Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, rows.Err()
}

func (r *TodoRepository) GetByID(id int64) (*model.Todo, error) {
	var t model.Todo
	query := `SELECT id, title, description, status, created_at, updated_at FROM todos WHERE id=$1`
	err := r.db.QueryRow(query, id).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("todo not found")
	}
	return &t, err
}

func (r *TodoRepository) Update(id int64, req *model.UpdateTodoRequest) error {
	query := `UPDATE todos SET title=COALESCE(NULLIF($1,''), title),
							  description=COALESCE(NULLIF($2,''), description),
							  status=COALESCE(NULLIF($3,''), status),
							  updated_at=$4
						  WHERE id=$5`
	_, err := r.db.Exec(query, req.Title, req.Description, req.Status, time.Now(), id)
	return err
}

func (r *TodoRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM todos WHERE id=$1`, id)
	return err
}
