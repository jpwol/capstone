package engine

import "context"

type Scheduler interface {
	Schedule(task *TaskNode) error
	Next(ctx context.Context, workerID int) (*TaskNode, error)
	Shutdown()
}

type InjectionQueue struct {
     tasks chan Task
     //The actual function is in Task.TaskFunc
     }

func NewInQueue() *InjectionQueue {
     return &InjectionQueue{
     	    tasks: make(chan Task),
	    }
     }

func (q *InjectionQueue) Enqueue(ctx context.Context, task Task) error {
     select {
     	    case q.tasks <- task:
	    	 return nil
	    case <-ctx.Done():
	    	 return ctx.Err()
	}
}

