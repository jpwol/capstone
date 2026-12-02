package engine

import (
	"context"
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


type Engine struct {
	graph *Graph
	scheduler Scheduler
	completions chan Completion
}

func NewEngine(graph *Graph, scheduler Scheduler) *Engine {
	return &Engine{
		graph: graph,
		scheduler: scheduler,
		completions: make(chan Completion),
	}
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

// IMPORTANT: This function needs an exit condition besides cancellation.
// 						A private field of Engine to track running state or should-close would be sufficient.
//					  Additioanlly, consider providing the users a Quit() function to optionally quit on specific error
func (e *Engine) Run(parent context.Context) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	for {
		select {
		case completion := <-e.completions:
			if err := e.processCompletion(completion); err != nil {
			// currently returning on error which will kill loop. propbably want some way of handling errors to preserve loop
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// TODO: Consider not returning errors here, but using proposed errfunc from above to decide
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
