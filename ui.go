package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/sqweek/dialog"
)

func promptSourceFile() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	entries, err := os.ReadDir(cwd)
	if err != nil {
		return "", err
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}

	if len(files) == 0 {
		return "", fmt.Errorf("no files found in %s", cwd)
	}

	var selectedFile string
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(fmt.Sprintf("Select file in %s:", filepath.Base(cwd))).
				Options(huh.NewOptions(files...)...).
				Value(&selectedFile),
		),
	)

	if err := form.Run(); err != nil {
		return "", err
	}

	return filepath.Join(cwd, selectedFile), nil
}

func promptConversionOptions(inputPath, srcExt string, formats []string, useGUI bool) (string, string, error) {
	var targetFormat string

	formatForm := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title(fmt.Sprintf("Convert .%s to:", srcExt)).
				Options(huh.NewOptions(formats...)...).
				Value(&targetFormat),
		),
	)

	if err := formatForm.Run(); err != nil {
		return "", "", err
	}

	baseName := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))
	defaultFileName := fmt.Sprintf("%s.%s", baseName, targetFormat)
	defaultDir := filepath.Dir(inputPath)

	if useGUI {
		outputPath, err := dialog.File().
			Title("Save converted file as...").
			SetStartDir(defaultDir).
			SetStartFile(defaultFileName).
			Save()
		return targetFormat, outputPath, err
	}

	outputDir := defaultDir
	dirForm := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Output directory:").
				Value(&outputDir),
		),
	)

	if err := dirForm.Run(); err != nil {
		return "", "", err
	}

	return targetFormat, filepath.Join(outputDir, defaultFileName), nil
}

func waitForAnyKey() {
	fmt.Println("Press any key to exit...")
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "pause > nul")
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Run()
	} else {
		exec.Command("stty", "-F", "/dev/tty", "cbreak", "min", "1").Run()
		exec.Command("stty", "-F", "/dev/tty", "-echo").Run()
		defer exec.Command("stty", "-F", "/dev/tty", "echo").Run()
		defer exec.Command("stty", "-F", "/dev/tty", "-cbreak").Run()

		b := make([]byte, 1)
		os.Stdin.Read(b)
	}
	println()
}
