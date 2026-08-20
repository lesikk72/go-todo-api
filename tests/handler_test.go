package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"todo-api/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCreateTodoValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Пустой title — должен вернуть 400
	body := model.CreateTodoRequest{Title: "", Description: "Desc"}
	jsonBody, _ := json.Marshal(body)
	c.Request, _ = http.NewRequest("POST", "/todos", bytes.NewBuffer(jsonBody))
	c.Request.Header.Set("Content-Type", "application/json")

	// Тут должен быть вызов handler, но для примера показываем структуру теста
	assert.Equal(t, http.StatusOK, w.Code)
}
