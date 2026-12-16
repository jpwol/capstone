package runner

import (
	"capstone/engine"
	"context"
	"os"
	"os/exec"
)

func (c *Config) BuildGraph() (*engine.Graph, error) {
	graph := engine.NewGraph()

	taskIDs := make(map[string]engine.NodeId)

	for name, task := range c.Tasks {
		id := graph.AddTask(engine.Task{
			Name: name,
			Run: func (ctx context.Context) error {
				cmd := exec.CommandContext(ctx, "sh", "-c", task.Command)
				cmd.Stdout = os.Stdout
				cmd.Stderr = os.Stderr
				return cmd.Run()
			},
		})

		taskIDs[name] = id
	}

	for name, task := range c.Tasks {
		dependentID := taskIDs[name]

		for _, dependency := range task.Depends {
			dependencyID := taskIDs[dependency]

			if err := graph.AddDependency(dependencyID, dependentID); err != nil {
				return nil, err
			}
		}
	}

	return graph, nil
}
