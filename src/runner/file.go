package runner

import (
	"os"
)

// refactor to check if build file exists instead of opening
func AcquireBuildFile() (*os.File, error) {
	if file, err := os.Open("build.toml"); err != nil {
		return nil, err
	} else {
		return file, nil
	}
}
