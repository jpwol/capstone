package engine

import (
	"context"
	"errors"
)

var (
	ErrSchedulerClosed = errors.New("foo")
)

// TODO: implement package level errors to allow the user to decide how to handle them
// 		
//   var (
//	  SomeError = errors.New("this is specific error")
//   )
//
// returning the error
//
//   return fmt.Errorf("%w: some error text: %d", SomeError, id)
//
// Then when processing,
//
//   if errors.Is(err, SomeError) {}

type ErrFunc func(ctx context.Context, err error) error

type Engine struct {
	graph      *Graph
	scheduler  Scheduler
	workerPool *WorkerPool
	errfunc    ErrFunc
	completions chan Completion

	remainingTasks int
}

func NewEngine(graph *Graph, scheduler Scheduler, n int, errfunc ErrFunc) *Engine {
	completions := make(chan Completion)
	workerPool := NewWorkerPool(n, completions, scheduler)
	e := &Engine{
		graph: graph,
		scheduler: scheduler,
		errfunc: errfunc,
		completions: completions,
		workerPool: workerPool,
		remainingTasks: 0,
	}

	return e
}

func (e *Engine) initialize(ctx context.Context) error {
	ready, err := e.graph.Initialize()
	if err != nil {
		return err;
	}

	e.remainingTasks = e.graph.TaskCount()
	if e.remainingTasks == 0 {
		return nil
	}

	e.workerPool.Start(ctx)

	for _, task := range ready {
		if err := e.scheduler.Schedule(task); err != nil {
			return err;
		}
	}

	return nil
}

func (e *Engine) Run(parent context.Context) error {
	ctx, cancel := context.WithCancel(parent)
	defer func() {
		e.scheduler.Shutdown()
		cancel()
		e.workerPool.Wait()
	}()

	if err := e.initialize(ctx); err != nil {
		return err
	}


	for e.remainingTasks > 0 {
		select {
		case completion := <-e.completions:
			if completion.Start {
				err := e.graph.StartTask(completion.ID)
				completion.ack <- err

				if err != nil {
					return err
				}
				continue
			}

			if err := e.processCompletion(ctx, completion); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}

func (e *Engine) processCompletion(ctx context.Context, completion Completion) error {
	if completion.Err != nil {
		blocked, err := e.graph.FailTask(completion.ID)
		if err != nil {
			return err
		}

		e.remainingTasks -= 1 + len(blocked)

		if e.errfunc != nil {
			if err := e.errfunc(ctx, completion.Err); err != nil {
				return err
			}
		}

		return nil
	}

	ready, err := e.graph.CompleteTask(completion.ID)
	if err != nil {
		return err
	}

	e.remainingTasks--

	for _, task := range ready {
		if err := e.scheduler.Schedule(task); err != nil {
			return err
		}
	}

	return nil
}
