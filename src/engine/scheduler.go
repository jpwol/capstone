package engine

import "context"

type Scheduler interface {
	Schedule(task *TaskNode) error
	Next(ctx context.Context, workerID int) (*TaskNode, error)
	Shutdown()
}



type InjectionQueue struct {
     tasks chan TaskNode
     //The actual function is in Task.TaskFunc
     }

func NewInQueue(ctx contex.Context) *InjectionQueue {
     return &InjectionQueue{
     	    tasks: make(chan Task),
	    ctx: ctx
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

func (q *InjectionQueue) Dequeue() TaskNode{
     select {
     case tmp <-q.tasks:
     	  return tmp
     //case <-ctx.Done:
     //	  return ctx.Err()
	  }
}

type SchedulerReg struct{
     IQ 	  InjectionQueue
     ctx	  context.Context
}     

func NewScheduler(ctx context.Context) *SchedulerReg{
     //either have ctx: ctx and pass it as an arg or
     if ctx == nil{
     	ctx, cancel = context.WithCancel(context.TODO())
	}
     InQ = NewInQueue(ctx)
     return &SchedulerReg{
         IQ:  InQ,
         ctx: ctx,
	 }
}



func (s SchedulerReg) Schedule(task *TaskNode) error{
     s.Enqueue(s.ctx, task)
     }
func (s SchedulerReg) Next(ctx, workerID) (*TaskNode, error){
     //right now worker ID does nothing, is just an int that it takes
     select {
     case <-ctx.Done:
        return (nil, ctx.Err())
     case tmp <-s.q.tasks:
          return (tmp, nil)
}

func (s SchedulerReg) Shutdown(){
     cancel()
     }