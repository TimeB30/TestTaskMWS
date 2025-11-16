package git

import (
	"fmt"
	"mws/internal/executor"
)

type GitProvider interface {
	Clone(url, dest string) ([]byte, error)
}

type Git struct{}

func (g *Git) Clone(url, dest string) error {
	exc := executor.New("")
	output, err := exc.Execute("git", "clone", url, dest)
	if err != nil {
		return fmt.Errorf("Error cloning repository: %s", string(output))
	}
	return nil
}

func NewGit() *Git {
	return &Git{}
}
