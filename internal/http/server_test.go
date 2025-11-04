package http_test

import (
	"bytes"
	"encoding/json"
	"github.com/Asparagusssa/PERX/internal/constant"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Asparagusssa/PERX/internal/core"
	apphttp "github.com/Asparagusssa/PERX/internal/http"
)

type mockConfig struct{}

func (m *mockConfig) GetMaxWorkers() int64 { return 2 }

func setupTestServer() *apphttp.Server {
	cfg := &mockConfig{}
	srv := apphttp.NewServer(cfg)
	return srv
}

func TestHandleAddTask_Success(t *testing.T) {
	server := setupTestServer()

	body := []byte(`{
		"n": 5,
		"d": 1.0,
		"n1": 1.0,
		"i": 0.5,
		"ttl": 2.0
	}`)

	req := httptest.NewRequest(http.MethodPost, "/tasks/add", bytes.NewReader(body))
	w := httptest.NewRecorder()

	serverHandler := http.HandlerFunc(server.HandleAddTask)
	serverHandler.ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s, получен: %d", constant.ERR_CODE_200, resp.StatusCode)
	}

	var msg string
	if err := json.NewDecoder(resp.Body).Decode(&msg); err != nil {
		t.Fatalf("%s: %v", constant.ERR_PARSING_RESP, err)
	}

	if msg != "задача поставлена в очередь" {
		t.Errorf("%s: %s", constant.ERR_UNEXPECTED_RESP, msg)
	}
}

func TestHandleAddTask_WrongMethod(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodGet, "/tasks/add", nil)
	w := httptest.NewRecorder()

	http.HandlerFunc(server.HandleAddTask).ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("%s, получен: %d", constant.ERR_CODE_405, resp.StatusCode)
	}
}

func TestHandleAddTask_BadRequest(t *testing.T) {
	server := setupTestServer()

	body := []byte(`{ "n": 0, "d": -1, "i": 0, "ttl": -5 }`)
	req := httptest.NewRequest(http.MethodPost, "/tasks/add", bytes.NewReader(body))
	w := httptest.NewRecorder()

	http.HandlerFunc(server.HandleAddTask).ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("%s, получен: %d", constant.ERR_CODE_400, resp.StatusCode)
	}
}

func TestHandleGetTasks(t *testing.T) {
	server := setupTestServer()

	task := &core.Task{
		ID:            uuid.NewString(),
		CountElements: 3,
		Delta:         1.0,
		StartValue:    1.0,
		Interval:      0.1,
		TTL:           1.0,
		CreatedAt:     time.Now(),
		Status:        core.StatusQueued,
	}

	server.Pool.AddTask(task)

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	w := httptest.NewRecorder()

	http.HandlerFunc(server.HandleGetTasks).ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("%s, получен: %d", constant.ERR_CODE_200, resp.StatusCode)
	}

	var data []apphttp.GetTaskResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		t.Fatalf("%s: %v", constant.ERR_PARSING_RESP, err)
	}

	if len(data) == 0 {
		t.Fatalf("%s: ожидалась хотя бы одна задача", constant.ERR_UNEXPECTED_RESP)
	}

	if data[0].N != 3 {
		t.Errorf("%s: ожидался N=3, получен %d", constant.ERR_UNEXPECTED_RESP, data[0].N)
	}
}

func TestHandleGetTasks_WrongMethod(t *testing.T) {
	server := setupTestServer()

	req := httptest.NewRequest(http.MethodPost, "/tasks", nil)
	w := httptest.NewRecorder()

	http.HandlerFunc(server.HandleGetTasks).ServeHTTP(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("%s, получен: %d", constant.ERR_CODE_405, resp.StatusCode)
	}
}
