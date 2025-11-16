package executor

import (
	"fmt"
	"os/exec"
)

type ExecutorProvider interface {
	Execute(name string, args ...string) ([]byte, error)
}

type Executor struct {
	path string
}

func New(p string) *Executor {
	return &Executor{
		path: p,
	}
}

func (e *Executor) Execute(name string, args ...string) ([]byte, error) {
	cmd := exec.Command(name, args...)
	if e.path != "" {
		cmd.Dir = e.path
	}
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%s \n %s", string(output), err)
	}
	return output, nil
}

func (e *Executor) LookPath(path string) (string, error) {
	return exec.LookPath(path)
}
