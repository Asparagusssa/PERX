package core

import (
	"sync"
	"time"
)

type TaskStatus string

const (
	StatusQueued  TaskStatus = "В очереди"
	StatusRunning TaskStatus = "В процессе"
	StatusDone    TaskStatus = "Завершена"
)

type Task struct {
	mu sync.RWMutex `json:"-"`

	ID               string     `json:"id"`
	CountElements    int        `json:"n"`
	Delta            float64    `json:"d"`
	StartValue       float64    `json:"n1"`
	Interval         float64    `json:"i"`
	TTL              float64    `json:"ttl"`
	CreatedAt        time.Time  `json:"created_at"`
	StartedAt        *time.Time `json:"started_at,omitempty"`
	FinishedAt       *time.Time `json:"finished_at,omitempty"`
	CurrentIteration int        `json:"current_iteration"`
	Status           TaskStatus `json:"status"`
	Result           float64    `json:"result"`
}

// Snapshot делаю копию задачи чтобы избежать гонки
func (t *Task) Snapshot() Task {
	t.mu.RLock()
	defer t.mu.RUnlock()

	copyTask := Task{
		ID:               t.ID,
		CountElements:    t.CountElements,
		Delta:            t.Delta,
		StartValue:       t.StartValue,
		Interval:         t.Interval,
		TTL:              t.TTL,
		CreatedAt:        t.CreatedAt,
		CurrentIteration: t.CurrentIteration,
		Status:           t.Status,
		Result:           t.Result,
	}

	if t.StartedAt != nil {
		tmp := *t.StartedAt
		copyTask.StartedAt = &tmp
	}
	if t.FinishedAt != nil {
		tmp := *t.FinishedAt
		copyTask.FinishedAt = &tmp
	}

	return copyTask
}

// сеттеры и один аддер)
func (t *Task) setStatus(status TaskStatus) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Status = status
}

func (t *Task) setStarted(at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.StartedAt = &at
}

func (t *Task) setFinished(at time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.FinishedAt = &at
}

func (t *Task) addResult(delta float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Result += delta
}

func (t *Task) setResult(val float64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Result = val
}

func (t *Task) setCurrentIteration(it int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.CurrentIteration = it
}
