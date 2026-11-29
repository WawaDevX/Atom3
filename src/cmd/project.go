package main

import (
	"Atom3/src/cmd/components"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/charmbracelet/huh"
)

func InitNewProject() {
	projectName := "Project"
	projectFolder := "."
	version := "1.0.0"

	huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project name:").
				Value(&projectName),

			huh.NewFilePicker().
				Title("Project folder:"). /*  */
				DirAllowed(true).
				FileAllowed(false).
				Value(&projectFolder),

			huh.NewInput().
				Title("Project version:").
				Value(&version),
		),
	).WithTheme(huh.ThemeDracula()).Run()

	loading := components.StartSpinner("Creating project...", true)
	configure(projectName, version, projectFolder)
	loading.Stop()
}

type Config struct {
	Name    string `toml:"name"`
	Version string `toml:"version"`
}

func configure(projectName string, version string, path string) {
	config := Config{
		Name:    projectName,
		Version: version,
	}

	file, err := os.Create(filepath.Join(path, "atom.toml"))
	if err != nil {
		fmt.Println("Internal error occured!")
	}
	defer file.Close()
	encoder := toml.NewEncoder(file)
	encoder.Encode(config)
}
