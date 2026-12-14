package runner

import (
	"testing"
	"os"
)

func TestParseConfig(t *testing.T) {
	config_string := 
	`[tasks.compile]
	command = "gcc -c src/*.c"

	[tasks.link]
	command = "gcc *.o -o app"
	depends = ["compile"]

	[tasks.test]
	command = "go test ./..."`

	config_file, err := os.Create("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}
	config_file.Write([]byte(config_string))
	config_file.Close()



 	config, err := ParseConfig("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}

	for name, task := range config.Tasks {
		t.Log("Task:", name)
		t.Log("Command:", task.Command)
		t.Log("Dependencies:", task.Depends)
	}

	if err := os.Remove("testbuild.toml"); err != nil {
		t.Fatal(err)
	}
}

func TestValidate(t *testing.T) {
	config_string := 
	`[tasks.should_fail]
	command = ""`

	config_file, err := os.Create("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}
	config_file.Write([]byte(config_string))
	config_file.Close()

 	config, err := ParseConfig("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}

	if err := config.Validate(); err != nil {
		t.Log(err)
	} else {
		t.Fatal("Didn't catch empty command")
	}

	config_string = 
	`[tasks.should_fail2]
	command = " "`

	config_file, err = os.Create("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}
	config_file.Write([]byte(config_string))
	config_file.Close()

	config, err = ParseConfig("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}

	if err := config.Validate(); err != nil {
		t.Log(err)
	} else {
		t.Fatal("Didn't catch empty command")
	}

	config_string = 
	`[tasks.should_fail3]
	command = "foo"
	depends = ["NIL"]`

	config_file, err = os.Create("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}
	config_file.Write([]byte(config_string))
	config_file.Close()

	config, err = ParseConfig("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}

	if err := config.Validate(); err != nil {
		t.Log(err)
	} else {
		t.Fatal("Didn't catch nonexistant dependency")
	}

	config_string = 
	`[tasks.should_fail4]
	command = "foo"
	depends = ["should_fail4"]`

	config_file, err = os.Create("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}
	config_file.Write([]byte(config_string))
	config_file.Close()

	config, err = ParseConfig("testbuild.toml")
	if err != nil {
		t.Fatal(err)
	}

	if err := config.Validate(); err != nil {
		t.Log(err)
	} else {
		t.Fatal("Didn't catch self dependency")
	}

	if err := os.Remove("testbuild.toml"); err != nil {
		t.Fatal(err)
	}
}

