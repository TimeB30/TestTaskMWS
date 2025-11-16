package modules

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mws/internal/executor"
)

type Module struct {
	Path      string `json:"Path"`
	Version   string `json:"Version"`
	Main      bool   `json:"Main"`
	GoVersion string `json:"GoVersion"`
	Indirect  bool   `json:"Indirect"`
	Update    *struct {
		Path    string `json:"Path"`
		Version string `json:"Version"`
	} `json:"Update"`
}

type GoModuleProvider interface {
	ListModules(path string) ([]Module, error)
}
type GoModule struct {
	Modules []Module
	Path    string
}

func (m *GoModule) ListModules() ([]Module, error) {
	goModDirs, err := m.FindGoModDirs(m.Path)
	if err != nil {
		return nil, err
	}
	if len(goModDirs) == 0 {
		return nil, fmt.Errorf("No Go modules found")
	}
	var Modules []Module
	for _, path := range goModDirs {
		exc := executor.New(path)
		output, err := exc.Execute("go", "list", "-m", "-u", "-json", "all")
		if err != nil {
			return nil, fmt.Errorf("Error while parsion go.mod: %s", string(output))
		}
		dec := json.NewDecoder(bytes.NewReader(output))

		for {
			var m Module
			if err = dec.Decode(&m); err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				return nil, fmt.Errorf("Error while parsion go.mod: %s", string(output))
			}
			Modules = append(Modules, m)
		}
	}
	return Modules, nil
}

func (m *GoModule) ShowUpdates() error {
	modules, err := m.ListModules()
	if err != nil {
		return err
	}
	isUpToDate := true
	for _, module := range modules {
		if module.Main {
			fmt.Println("Module: ", module.Path, "\nGo version ", module.GoVersion, "\nModules to update:")
			isUpToDate = true

		} else if module.Update != nil {
			isUpToDate = false
			fmt.Println(module.Path, module.Version, "-->", module.Update.Version)
		}
	}
	if isUpToDate {
		fmt.Println("Everything is up to date!")
	}
	return nil
}

func New(path string) *GoModule {
	return &GoModule{
		Path:    path,
		Modules: []Module{},
	}

}
