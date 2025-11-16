package main

import (
	"fmt"
	"log"
	"mws/internal/executor"
	"mws/internal/git"
	"mws/internal/modules"
	"mws/pkg/utils"
	"os"
	"path/filepath"
)

func fatalWithClenUp(tmpDir string, err error) {
	_ = os.RemoveAll(tmpDir)
	log.Fatal(err)
}
func main() {
	var repoUrl string
	fmt.Println("Enter repository url:")
	_, err := fmt.Scanf("%s", &repoUrl)
	if err != nil {
		log.Fatal(err)
	}

	exc := executor.New("")
	if _, err := exc.LookPath("git"); err != nil {
		log.Fatal("Error: git not found", err)
	}
	if _, err := exc.LookPath("go"); err != nil {
		log.Fatal("Error: go not found", err)
	}
	
	tmpDir := "./repotmp"
	_ = os.RemoveAll(tmpDir)
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		log.Fatal("Erro while creating cache folder", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	repoUrlNormalized := utils.NomalizePath(repoUrl)
	destinationDir := filepath.Join(tmpDir, repoUrlNormalized)
	gitClient := git.NewGit()
	err = gitClient.Clone(repoUrl, destinationDir)
	if err != nil {
		fatalWithClenUp(tmpDir, err)
	}
	moduleClient := modules.New(destinationDir)
	err = moduleClient.ShowUpdates()
	if err != nil {
		fatalWithClenUp(tmpDir, err)
	}

}
