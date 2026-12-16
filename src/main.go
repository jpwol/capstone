package main

import (
	"capstone/engine"
	"capstone/runner"
	"context"
	"fmt"
	"os"
	"strconv"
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
	sched = engine.NewScheduler(nil, 10)

	var numWorkers int
	args := os.Args[1:]
	if (len(args) > 0) {
		n, err := strconv.ParseInt(args[0], 10, 0)
		if err != nil {
			fmt.Printf("error: %s not a number\n", args[0])
			return
		}

		numWorkers = int(n)
	} else {
		numWorkers = 4
	}

	eng := engine.NewEngine(graph, sched, numWorkers, func(ctx context.Context, err error) error { return nil })

	parent := context.Background()

	err = eng.Run(parent)
	if err != nil {
		fmt.Println(err)
	}
}
