package http

import (
	"encoding/json"
	"fmt"
	"github.com/Asparagusssa/PERX/config"
	"github.com/Asparagusssa/PERX/internal/core"
	"github.com/google/uuid"
	"net/http"
	"time"
)

const (
	ERR_METHOD_NOT_ALLOWED = "метод недоступен"
	ERR_BAD_REQUEST        = "входные параметры запроса имеют ошибки"
	ERR_WRONG_DATA         = "некорректные параметры"
)

type Server struct {
	Pool *core.TaskPool
}

func NewServer(cfg config.ServerConfigInterface) *Server {
	pool := core.NewTaskPool(cfg.GetMaxWorkers())
	pool.Run()
	return &Server{Pool: pool}
}

func (s *Server) Start() error {
	http.HandleFunc("/tasks/add", s.HandleAddTask)
	http.HandleFunc("/tasks", s.HandleGetTasks)

	fmt.Println("server running on localhost:8000")
	if err := http.ListenAndServe(":8000", nil); err != nil {
		return err
	}

	return nil
}

type addTaskDTO struct {
	CountElements int     `json:"n"`
	Delta         float64 `json:"d"`
	StartValue    float64 `json:"n1"`
	Interval      float64 `json:"i"`
	TTL           float64 `json:"ttl"`
}

func (s *Server) HandleAddTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, ERR_METHOD_NOT_ALLOWED, http.StatusMethodNotAllowed)
		return
	}

	var req addTaskDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, ERR_BAD_REQUEST, http.StatusBadRequest)
		return
	}

	if req.CountElements <= 0 || req.Interval <= 0 || req.TTL < 0 {
		http.Error(w, ERR_WRONG_DATA, http.StatusBadRequest)
		return
	}

	task := &core.Task{
		ID:            uuid.NewString(),
		CountElements: req.CountElements,
		Delta:         req.Delta,
		StartValue:    req.StartValue,
		Interval:      req.Interval,
		TTL:           req.TTL,
		CreatedAt:     time.Now(),
		Status:        core.StatusQueued,
	}

	go s.Pool.AddTask(task)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode("задача поставлена в очередь")
}

type GetTaskResponse struct {
	QueueNumber      int             `json:"queue_number"`
	N                int             `json:"n"`
	D                float64         `json:"d"`
	N1               float64         `json:"n1"`
	I                float64         `json:"i"`
	TTL              float64         `json:"ttl"`
	CurrentIteration int             `json:"current_iteration"`
	Status           core.TaskStatus `json:"status"`
	Result           float64         `json:"result"`
	CreatedAt        time.Time       `json:"created_at"`
	StartedAt        *time.Time      `json:"started_at"`
	FinishedAt       *time.Time      `json:"finished_at"`
}

func (s *Server) HandleGetTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, ERR_METHOD_NOT_ALLOWED, http.StatusMethodNotAllowed)
		return
	}

	tasks := s.Pool.GetTasks()
	response := make([]GetTaskResponse, 0, len(tasks))

	for i, t := range tasks {
		response = append(response, GetTaskResponse{
			QueueNumber:      i + 1,
			N:                t.CountElements,
			D:                t.Delta,
			N1:               t.StartValue,
			I:                t.Interval,
			TTL:              t.TTL,
			CurrentIteration: t.CurrentIteration,
			Status:           t.Status,
			Result:           t.Result,
			CreatedAt:        t.CreatedAt,
			StartedAt:        t.StartedAt,
			FinishedAt:       t.FinishedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
