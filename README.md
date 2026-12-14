# Capstone (title pending)

#### Tests

Run unit tests from the `src` directory with

```go
go test -v ./...
```

To specifically run `engine` tests,

```go
go test -v ./engine
```

#### Build File

- Should be named `build.toml`
- Named tasks have section titles `[tasks.name]`
- Fields of a section can be `command`, `depends`,
  - `command` is a command string
  - `depends` is an array of named tasks
