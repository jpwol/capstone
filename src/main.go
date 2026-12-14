package main

import (
	"capstone/engine"
	"capstone/runner"
	"context"
	"fmt"
)

func main() {
	config, err := runner.ParseConfig("build.toml")
	if err != nil {
		fmt.Println("error: ", err.Error())
	}

	if err := config.Validate(); err != nil {
		fmt.Println("error: ", err.Error())
	}

	graph, err := config.BuildGraph()
	if err != nil {
		fmt.Println("error: ", err.Error())
	}
	
	var sched engine.Scheduler
	eng := engine.NewEngine(graph, sched, func(ctx context.Context, err error) error { return nil })
	eng.Initialize()

	// ctx := context.Background()

	fmt.Println("foo!")

	// eng.Run(ctx)
}
