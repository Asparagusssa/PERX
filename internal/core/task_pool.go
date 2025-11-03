package core

import (
	"sync"
	"time"
)

type TaskPool struct {
	mu       sync.RWMutex
	tasks    []*Task
	taskChan chan *Task
	max      int64
}

func NewTaskPool(maxGoroutines int64) *TaskPool {
	tp := &TaskPool{
		mu:       sync.RWMutex{},
		taskChan: make(chan *Task, maxGoroutines),
		max:      maxGoroutines,
	}
	return tp
}

func (tp *TaskPool) Run() {
	for i := int64(0); i < tp.max; i++ {
		go func() {
			for task := range tp.taskChan {
				tp.runTask(task)
			}
		}()
	}
}

func (tp *TaskPool) runTask(t *Task) {
	t.setStarted(time.Now())
	t.setStatus(StatusRunning)

	t.setResult(t.StartValue)

	ticker := time.NewTicker(time.Duration(t.Interval * float64(time.Second)))
	defer ticker.Stop()

	for i := 1; i <= t.CountElements; i++ {
		<-ticker.C
		t.addResult(t.Delta)
		t.setCurrentIteration(i)
	}

	t.setFinished(time.Now())
	t.setStatus(StatusDone)

	go tp.cleanupTask(t)
}

func (tp *TaskPool) AddTask(t *Task) {
	tp.mu.Lock()
	tp.tasks = append(tp.tasks, t)
	tp.mu.Unlock()
	tp.taskChan <- t
}

func (tp *TaskPool) GetTasks() []*Task {
	tp.mu.RLock()
	defer tp.mu.RUnlock()

	out := make([]*Task, 0, len(tp.tasks))
	for _, t := range tp.tasks {
		copyTask := t.Snapshot()
		cp := copyTask
		out = append(out, &cp)
	}
	return out
}

func (tp *TaskPool) cleanupTask(t *Task) {
	time.Sleep(time.Duration(t.TTL * float64(time.Second)))

	tp.mu.Lock()
	defer tp.mu.Unlock()
	for i, task := range tp.tasks {
		if task.ID == t.ID {
			tp.tasks = append(tp.tasks[:i], tp.tasks[i+1:]...)
			break
		}
	}
}
