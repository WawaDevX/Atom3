package parser

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

/* Import states used to track module loading progress and prevent circular import loops */
const (
	moduleUnvisited = iota
	moduleLoading
	moduleLoaded
)

/* 16NB line size limit */
const maxSourceLineSize = 16 * 1024 * 1024

func RunFile(filename string) {
	path, err := filepath.Abs(filename)
	if err != nil {
		RaiseException("Error resolving file path: "+err.Error(), ErrInternal)
		return
	}
	runFile(path, "")
}

func ImportFile(name string) {
	if filepath.Ext(name) != ".atom" {
		name += ".atom"
	}
	base := "."
	if currentFile != "" {
		base = filepath.Dir(currentFile)
	}
	path, err := filepath.Abs(filepath.Join(base, name))
	if err != nil {
		RaiseException("Error resolving import path: "+err.Error(), ErrInternal)
		return
	}
	module := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	runFile(path, module)
}

func runFile(filename, module string) {
	switch importedFiles[filename] {
	case moduleLoading:
		return
	case moduleLoaded:
		return
	}

	file, err := os.Open(filename)
	if err != nil {
		RaiseException("Error opening file: "+err.Error(), ErrInternal)
		return
	}
	defer file.Close()

	importedFiles[filename] = moduleLoading
	previousFile := currentFile
	previousModule := currentModule
	currentFile = filename
	currentModule = module
	currentLine = 0
	defer func() {
		currentFile = previousFile
		currentModule = previousModule
	}()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), maxSourceLineSize)
	for scanner.Scan() {
		currentLine++
		RunLine(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		RaiseException("Error reading file: "+err.Error(), ErrInternal)
	}

	importedFiles[filename] = moduleLoaded
}
