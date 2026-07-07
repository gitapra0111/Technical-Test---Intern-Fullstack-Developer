package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func setupTestApp() *fiber.App {
	app := fiber.New()
	app.Get("/tasks", GetTasks)
	app.Get("/tasks/:id", GetTask)
	app.Post("/tasks", CreateTask)
	app.Delete("/tasks/:id", DeleteTask)
	return app
}

func resetStore() {
	store.Tasks = []models.Task{
		{ID: 1, Title: "Learn Go", Done: false},
		{ID: 2, Title: "Build API", Done: false},
	}
}

func TestGetTaskReturnsNotFoundForMissingTask(t *testing.T) {
	resetStore()
	app := setupTestApp()

	req := httptest.NewRequest(http.MethodGet, "/tasks/999", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestCreateTaskRejectsEmptyTitle(t *testing.T) {
	resetStore()
	app := setupTestApp()

	body := strings.NewReader(`{"title":"","done":false}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestDeleteTaskReturnsNotFoundForMissingTask(t *testing.T) {
	resetStore()
	app := setupTestApp()

	req := httptest.NewRequest(http.MethodDelete, "/tasks/999", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}
