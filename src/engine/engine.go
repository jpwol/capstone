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
	graph *Graph
	scheduler Scheduler
	errfunc ErrFunc
	completions chan Completion

	running bool
}

func NewEngine(graph *Graph, scheduler Scheduler, errfunc ErrFunc) *Engine {
	return &Engine{
		graph: graph,
		scheduler: scheduler,
		errfunc: errfunc,
		completions: make(chan Completion),

		running: true,
	}
}

func (e *Engine) Stop() {
	e.running = false
}

func (e *Engine) Initialize() error {
	ready, err := e.graph.Initialize()
	if err != nil {
		return err;
	}

	for _, task := range ready {
		if err := e.scheduler.Schedule(task); err != nil {
			return err;
		}
	}

	return nil
}

func (e *Engine) Run(parent context.Context) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	for e.running {
		select {
		case completion := <-e.completions:
			if err := e.processCompletion(completion); err != nil {
				e.errfunc(ctx, err)
			}
		case <-ctx.Done():
			e.errfunc(ctx, ctx.Err())
		}
	}

	return nil
}

func (e *Engine) processCompletion(completion Completion) error {
		if completion.Err != nil {
			return e.graph.FailTask(completion.ID, completion.Err)
		}

		ready, err := e.graph.CompleteTask(completion.ID)
		if err != nil {
			return err
		}

		for _, task := range ready {
			if err := e.scheduler.Schedule(task); err != nil {
				return err
			}
		}

		return nil
}
