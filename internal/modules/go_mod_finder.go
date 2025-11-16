package modules

import (
	"io/fs"
	"path/filepath"
)

func (m *GoModule) FindGoModDirs(root string) ([]string, error) {
	var dirs []string
	err := filepath.WalkDir(root, func(path string, dir fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if dir.IsDir() && (dir.Name() == ".git" || dir.Name() == ".idea") {
			return filepath.SkipDir
		}

		if !dir.IsDir() && dir.Name() == "go.mod" {
			dirs = append(dirs, filepath.Dir(path))
		}
		return nil
	})
	return dirs, err
}
