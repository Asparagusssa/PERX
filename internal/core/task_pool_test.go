package core_test

import (
	"fmt"
	"github.com/Asparagusssa/PERX/internal/constant"
	"github.com/Asparagusssa/PERX/internal/core"
	"sync"
	"testing"
	"time"
)

func TestTaskPool_AddAndGetTasks(t *testing.T) {
	pool := core.NewTaskPool(2)
	pool.Run()

	task := &core.Task{
		ID:            "id",
		CountElements: 5,
		Delta:         1.0,
		StartValue:    1.0,
		Interval:      0.1,
		TTL:           1.0,
		CreatedAt:     time.Now(),
		Status:        core.StatusQueued,
	}

	pool.AddTask(task)

	// время чтобы задачка успела начать выполняться (изза добавления в слайс не моментально)
	time.Sleep(50 * time.Millisecond)

	tasks := pool.GetTasks()
	if len(tasks) != 1 {
		t.Fatalf("%s: ожидалась 1 задача, получено %d", constant.ERR_UNEXPECTED_RESP, len(tasks))
	}
	if tasks[0].ID != "id" {
		t.Errorf("%s: ожидаемый ID 'id', получено %s", constant.ERR_UNEXPECTED_RESP, tasks[0].ID)
	}
	if tasks[0].Status != core.StatusRunning {
		t.Errorf("%s: ожидаемый статус задачи '%s', got %s", constant.ERR_UNEXPECTED_RESP, core.StatusRunning, tasks[0].Status)
	}
}

func TestTaskPool_TaskExecution(t *testing.T) {
	pool := core.NewTaskPool(1)
	pool.Run()

	task := &core.Task{
		ID:            "id",
		CountElements: 3,
		Delta:         2.0,
		StartValue:    1.0,
		Interval:      0.1,
		TTL:           1.0,
		CreatedAt:     time.Now(),
		Status:        core.StatusQueued,
	}

	pool.AddTask(task)

	// время чтобы задачка 100% выполнилась
	time.Sleep(350 * time.Millisecond)

	tasks := pool.GetTasks()
	if len(tasks) != 1 {
		t.Fatalf("%s: ожидалась 1 задача, получено %d", constant.ERR_UNEXPECTED_RESP, len(tasks))
	}

	t1 := tasks[0]
	if t1.Status != core.StatusDone {
		t.Errorf("%s: ожидался статус задачи '%s', got %s", constant.ERR_UNEXPECTED_RESP, core.StatusDone, t1.Status)
	}
	if t1.Result != 1.0+3*2.0 {
		t.Errorf("%s: ожидался результат = 7, получено %f", constant.ERR_UNEXPECTED_RESP, t1.Result)
	}
	if t1.CurrentIteration != 3 {
		t.Errorf("%s: ожидалось 3 итерации, получено %d", constant.ERR_UNEXPECTED_RESP, t1.CurrentIteration)
	}
}

func TestTaskPool_CleanupTask(t *testing.T) {
	pool := core.NewTaskPool(1)
	pool.Run()

	task := &core.Task{
		ID:            "task-3",
		CountElements: 1,
		Delta:         1.0,
		StartValue:    1.0,
		Interval:      0.1,
		TTL:           0.5,
		CreatedAt:     time.Now(),
		Status:        core.StatusQueued,
	}

	pool.AddTask(task)

	time.Sleep(300 * time.Millisecond)
	if len(pool.GetTasks()) == 0 {
		t.Fatal("задача удалилась слишком быстро")
	}

	time.Sleep(350 * time.Millisecond)
	if len(pool.GetTasks()) != 0 {
		t.Errorf("%s: ожидалось что задача удалится, но она все еще тут %d", constant.ERR_UNEXPECTED_RESP, len(pool.GetTasks()))
	}
}

func TestTaskPool_GetTasksCopy(t *testing.T) {
	pool := core.NewTaskPool(1)
	pool.Run()

	task := &core.Task{
		ID:            "task-4",
		CountElements: 1,
		Delta:         1.0,
		StartValue:    1.0,
		Interval:      0.01,
		TTL:           1.0,
		CreatedAt:     time.Now(),
		Status:        core.StatusQueued,
	}
	pool.AddTask(task)

	time.Sleep(100 * time.Millisecond)

	tasks := pool.GetTasks()
	if len(tasks) == 0 {
		t.Fatalf("%s: ожидалась хотя бы одна задача", constant.ERR_UNEXPECTED_RESP)
	}

	tasks[0].Result = 999
	tasks2 := pool.GetTasks()
	if tasks2[0].Result == 999 {
		t.Error("копия изменилась вместе с оригиналом")
	}
}

func TestTaskPool_Stress(t *testing.T) {
	const (
		numTasks   = 1000
		maxWorkers = 100
	)

	pool := core.NewTaskPool(maxWorkers)
	pool.Run()

	var wg sync.WaitGroup
	wg.Add(numTasks)

	start := time.Now()

	for i := 0; i < numTasks; i++ {
		task := &core.Task{
			ID:            fmt.Sprintf("%d", i),
			CountElements: 10,
			Delta:         1.0,
			StartValue:    0.0,
			Interval:      0.001,
			TTL:           1,
			CreatedAt:     time.Now(),
			Status:        core.StatusQueued,
		}

		go func(tk *core.Task) {
			defer wg.Done()
			pool.AddTask(tk)
		}(task)
	}

	wg.Wait()
	time.Sleep(100 * time.Millisecond)

	tasks := pool.GetTasks()
	doneCount := 0
	for _, tsk := range tasks {
		if tsk.Status == core.StatusDone {
			doneCount++
			expected := float64(tsk.CountElements)*tsk.Delta + tsk.StartValue
			if tsk.Result != expected {
				t.Errorf("задача %s выдала неверный результат: ожидалось %.2f, получено %.2f", tsk.ID, expected, tsk.Result)
			}
		}
	}

	elapsed := time.Since(start)

	dumpLenTasks := len(pool.GetTasks())

	if doneCount == 0 {
		t.Fatal("ни одна задача не выполнена")
	}

	if elapsed > 1*time.Second {
		t.Errorf("тест выполняется слишком долго: время выполнения %s для %d задач", elapsed, numTasks)
	}

	time.Sleep(1000 * time.Millisecond)

	if dumpLenTasks <= len(pool.GetTasks()) {
		t.Error("не очищаются истекшие задачи")
	}
}
