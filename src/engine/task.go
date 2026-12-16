package engine

import "context"

type TaskState int

const (
	Pending TaskState = iota
	Ready		  // 1
	Running		  // 2
	Completed	  // 3
	Failed		  // 4
	Blocked		  // 5
)

type Completion struct {
	ID    NodeId
	Err   error
	Start bool
	ack chan error
}

type TaskFunc func(context.Context) error

type Task struct {
	Name string
	Run  TaskFunc
}

type TaskNode struct {
	ID                    NodeId
	Task                  Task
	State                 TaskState
	remainingDependencies int
}
