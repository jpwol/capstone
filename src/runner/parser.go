package runner

import (
	"fmt"
	"strings"
	"github.com/BurntSushi/toml"
)

type Config struct {
	Tasks map[string]TaskConfig `toml:"tasks"`
}

type TaskConfig struct {
	Command string `toml:"command"`
	Depends []string `toml:"depends"`
}

func ParseConfig(path string) (Config, error) {
	var config Config

	_, err := toml.DecodeFile(path, &config)
	if err != nil {
		return Config{}, err
	}

	return config, nil
}

func (c *Config) Validate() error {
	if len(c.Tasks) == 0 {
		return fmt.Errorf("build configuration contains no tasks")
	}

	for name, task := range c.Tasks {
		if strings.TrimSpace(task.Command) == "" {
			return fmt.Errorf("task %q has an empty command", name)
		}

		for _, dependency := range task.Depends {
			if dependency == name {
				return fmt.Errorf("task %q depends on itself", name)
			}

			if _, exists := c.Tasks[dependency]; !exists {
				return fmt.Errorf("task %q depends on undefined task %q", name, dependency)
			}
		}
	}

	return nil
} 
