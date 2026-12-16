package engine

import (
"context"
"fmt"
"sync"
)
type Worker struct {
	ID          int
	completions chan<- Completion
	scheduler   Scheduler
}

// TODO: workers need a loop to keep processing. consider a separate function Run() that will have this loop and call Execute()
//
// Also, this is a generic worker. We could have this worker operate with both a centralized and work-stealing scheduler.
// The work stealing scheduler will hold an array of deques for all workers, and handle the stealing.
// Alternatively, we can have separate worker structures for the separate schedulers, which will allow us to better tune the scheduling.
// somethin to think about


func NewWorker(id int, completions chan Completion, scheduler Scheduler) *Worker{
	return &Worker{
		ID: id,
		completions: completions,
		scheduler: scheduler,
	}
}

func (w *Worker) Run(ctx context.Context) {
	for {
		task, err := w.scheduler.Next(ctx, w.ID)
		if err != nil {
			return
		}
		w.Execute(ctx, task)
	}
}

// Execute runs one task and reports the result. It never touches the graph
// or task.State: the engine goroutine owns those, which avoids a data race.
func (w *Worker) Execute(ctx context.Context, task *TaskNode) {
	ack := make(chan error, 1)


	select {
	case w.completions <- Completion{
		ID: task.ID,
		Start: true,
		ack: ack,
	}:
	case <-ctx.Done():
		return
	}
	select {
	case err := <-ack:
		if err != nil {
			return
		}
	case <-ctx.Done():
		return
	}

	err := w.safeRun(ctx, task)

	select {
    case w.completions <- Completion{
        ID:  task.ID,
        Err: err,
    }:
    case <-ctx.Done():
        return
    }
}

func (w *Worker) safeRun(ctx context.Context, task *TaskNode) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("task %q panicked: %v", task.Task.Name, r)
		}
	}()

	if task.Task.Run == nil {
		return fmt.Errorf("task %q has no Run function", task.Task.Name)
	}
	return task.Task.Run(ctx)
}

// WorkerPool starts N workers sharing one scheduler.
type WorkerPool struct {
	workers []*Worker
	wg      sync.WaitGroup
}

func NewWorkerPool(n int, completions chan Completion, scheduler Scheduler) *WorkerPool {
	p := &WorkerPool{}
	for i := 0; i < n; i++ {
		p.workers = append(p.workers, NewWorker(i, completions, scheduler))
	}
	return p
}

func (p *WorkerPool) Start(ctx context.Context) {
	for _, w := range p.workers {
		p.wg.Add(1)
		go func(w *Worker) {
			defer p.wg.Done()
			w.Run(ctx)
		}(w)
	}
}

// Wait blocks until every worker has exited (after Shutdown or ctx cancel).
func (p *WorkerPool) Wait() {
	p.wg.Wait()
}
