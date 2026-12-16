package engine

import "context"

type Scheduler interface {
	Schedule(task *TaskNode) error
	Next(ctx context.Context, workerID int) (*TaskNode, error)
	Shutdown()
}



type InjectionQueue struct {
     tasks chan *TaskNode
     }

func NewInQueue(capacity int) *InjectionQueue {
     return &InjectionQueue{
     	    tasks: make(chan *TaskNode, capacity),
	    }
     }

func (q *InjectionQueue) Enqueue(ctx context.Context, task *TaskNode) error {
     select {
     	    case q.tasks <- task:
	    	 return nil
	    case <-ctx.Done():
	    	 return ctx.Err()
	}
}

//func (q *InjectionQueue) Dequeue() TaskNode{
//     select {
//     case tmp <-q.tasks:
//     	  return tmp
     //case <-ctx.Done:
     //	  return ctx.Err()
//	  }
//}

type SchedulerReg struct{
     IQ 	  InjectionQueue
     ctx	  context.Context
     cancel context.CancelFunc
}     

func NewScheduler(parent context.Context, capacity int) *SchedulerReg{
     //either have ctx: ctx and pass it as an arg or
     if parent == nil{
     	parent = ctx.Background()
	}
	ctx, cancel := context.WithCancel(parent)
     return &SchedulerReg{
         IQ:  NewInQueue(capacity),
         ctx: ctx,
	 cancel: cancel,
	 }
}



func (s *SchedulerReg) Schedule(task *TaskNode) error{
	if s.ctx.Err() != nil {
		return ErrSchedulerClosed
	}
	return s.queue.Enqueue(s.ctx, task)
}
func (s SchedulerReg) Next(ctx, workerID) (*TaskNode, error){
     //right now worker ID does nothing, is just an int that it takes
select {
	case task := <-s.queue.tasks:
		return task, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.ctx.Done():
		return nil, ErrSchedulerClosed
	}
	}
func (s SchedulerReg) Shutdown(){
     s.cancel()
     }