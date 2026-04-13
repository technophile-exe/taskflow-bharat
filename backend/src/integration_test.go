package main_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	delivery_rest "github.com/taskflow/backend/src/delivery/rest"
	"github.com/taskflow/backend/src/internal/repository"
	"github.com/taskflow/backend/src/internal/usecase"
	"github.com/taskflow/backend/src/packages/common_utils/database"
	redis_pkg "github.com/taskflow/backend/src/packages/common_utils/redis"
	"github.com/taskflow/backend/src/utils"
)

var (
	testApp   *fiber.App
	setupOnce sync.Once
	appReady  bool
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func initTestApp() {
	setupOnce.Do(func() {
		cfg := &utils.Config{
			Env:            "test",
			ServerPort:     8080,
			ContextTimeout: 10 * time.Second,
			DBURL: fmt.Sprintf(
				"postgres://%s:%s@%s:%s/%s?sslmode=disable",
				getEnv("DB_USER", "taskflow"),
				getEnv("DB_PASSWORD", "taskflow_secret"),
				getEnv("DB_HOST", "localhost"),
				getEnv("DB_PORT", "5432"),
				getEnv("DB_NAME", "taskflow"),
			),
			JWTSecret:      "integration-test-secret",
			JWTExpiry:      24 * time.Hour,
			MigrationsPath: "file://../migrations",
			RedisURL:       getEnv("REDIS_URL", "redis://localhost:6379"),
			DBMaxConns:     25,
		}

		pool, err := database.NewPostgresPool(cfg)
		if err != nil {
			return
		}

		redisClient, err := redis_pkg.NewRedisClient(cfg)
		if err != nil {
			return
		}

		repo := repository.InitRepositories(pool)
		uc := usecase.InitUsecases(cfg, repo, redisClient)
		rd := delivery_rest.NewRestDelivery(cfg, uc)
		testApp = rd.App()
		appReady = true
	})
}

func getTestApp(t *testing.T) *fiber.App {
	t.Helper()
	initTestApp()
	if !appReady {
		t.Skip("integration tests require a running PostgreSQL instance")
	}
	return testApp
}

func doRequest(app *fiber.App, method, path string, body interface{}, headers map[string]string) *http.Response {
	var reqBody *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reqBody = bytes.NewReader(b)
	} else {
		reqBody = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, _ := app.Test(req, 5000)
	return resp
}

func parseBody(resp *http.Response) map[string]interface{} {
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	return result
}

// Test 1: POST /auth/register success returns 201 with token
func TestRegisterSuccess(t *testing.T) {
	app := getTestApp(t)

	email := fmt.Sprintf("test_%d@example.com", time.Now().UnixNano())
	resp := doRequest(app, "POST", "/auth/register", map[string]string{
		"name":     "Test User",
		"email":    email,
		"password": "password123",
	}, nil)

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	body := parseBody(resp)
	if body["success"] != true {
		t.Fatal("expected success=true")
	}
	data, ok := body["data"].(map[string]interface{})
	if !ok {
		t.Fatal("expected data object")
	}
	if data["token"] == nil {
		t.Fatal("expected token in response")
	}
	if data["user"] == nil {
		t.Fatal("expected user in response")
	}
}

// Test 2: POST /auth/login with wrong password returns 401
func TestLoginWrongPassword(t *testing.T) {
	app := getTestApp(t)

	// Register first
	email := fmt.Sprintf("login_test_%d@example.com", time.Now().UnixNano())
	doRequest(app, "POST", "/auth/register", map[string]string{
		"name":     "Login Test",
		"email":    email,
		"password": "correctpassword",
	}, nil)

	resp := doRequest(app, "POST", "/auth/login", map[string]string{
		"email":    email,
		"password": "wrongpassword",
	}, nil)

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

// Test 3: POST /auth/register with duplicate email returns 400
func TestRegisterDuplicateEmail(t *testing.T) {
	app := getTestApp(t)

	email := fmt.Sprintf("dup_%d@example.com", time.Now().UnixNano())
	payload := map[string]string{
		"name":     "Dup User",
		"email":    email,
		"password": "password123",
	}

	doRequest(app, "POST", "/auth/register", payload, nil)
	resp := doRequest(app, "POST", "/auth/register", payload, nil)

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

// Test 4: GET /projects without auth token returns 401
func TestProjectsRequiresAuth(t *testing.T) {
	app := getTestApp(t)

	resp := doRequest(app, "GET", "/projects/", nil, nil)

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

// Test 5: POST /projects/:id/tasks with missing title returns 400 with fields map
func TestCreateTaskValidationError(t *testing.T) {
	app := getTestApp(t)

	// Register and get token
	email := fmt.Sprintf("task_val_%d@example.com", time.Now().UnixNano())
	regResp := doRequest(app, "POST", "/auth/register", map[string]string{
		"name":     "Task Val User",
		"email":    email,
		"password": "password123",
	}, nil)
	if regResp.StatusCode != http.StatusCreated {
		t.Skip("could not register user for task validation test")
	}

	regBody := parseBody(regResp)
	data := regBody["data"].(map[string]interface{})
	token := data["token"].(string)

	// POST task with missing title (required field)
	resp := doRequest(app, "POST", "/projects/00000000-0000-0000-0000-000000000002/tasks",
		map[string]interface{}{
			"description": "missing title",
		},
		map[string]string{"Authorization": "Bearer " + token},
	)

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}

	body := parseBody(resp)
	errObj, ok := body["error"].(map[string]interface{})
	if !ok {
		t.Fatal("expected error object in response")
	}
	fields, ok := errObj["fields"].(map[string]interface{})
	if !ok || fields == nil {
		t.Fatal("expected fields map in error response")
	}
	if fields["title"] == nil {
		t.Fatalf("expected 'title' in fields, got: %v", fields)
	}
}
