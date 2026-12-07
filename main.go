package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
)

type Edge struct {
	From string
	To   string
	Run  func(src, dst string) error
}

var converters = []Edge{
	{From: "png", To: "jpg", Run: runFFmpeg},
	{From: "jpg", To: "png", Run: runFFmpeg},
	{From: "png", To: "webp", Run: runFFmpeg},
	{From: "webp", To: "png", Run: runFFmpeg},
	{From: "mp4", To: "avi", Run: runFFmpeg},
	{From: "avi", To: "mp4", Run: runFFmpeg},
	{From: "mp4", To: "mp3", Run: runFFmpeg},
	{From: "mp4", To: "gif", Run: runFFmpeg},
	{From: "mp3", To: "wav", Run: runFFmpeg},
	{From: "wav", To: "mp3", Run: runFFmpeg},
	{From: "md", To: "html", Run: runPandoc},
	{From: "html", To: "pdf", Run: runPandoc},
	{From: "md", To: "docx", Run: runPandoc},
	{From: "docx", To: "pdf", Run: runPandoc},
	{From: "json", To: "yaml", Run: copyMock},
	{From: "csv", To: "json", Run: copyMock},
}

func getReachableFormats(start string) []string {
	visited := map[string]bool{start: true}
	queue := []string{start}
	var result []string

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, edge := range converters {
			if edge.From == curr && !visited[edge.To] {
				visited[edge.To] = true
				queue = append(queue, edge.To)
				result = append(result, edge.To)
			}
		}
	}

	sort.Strings(result)
	return result
}

func findConversionRoute(start, target string) []Edge {
	type node struct {
		format string
		path   []Edge
	}
	visited := map[string]bool{start: true}
	queue := []node{{format: start, path: nil}}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		if curr.format == target {
			return curr.path
		}

		for _, edge := range converters {
			if edge.From == curr.format && !visited[edge.To] {
				visited[edge.To] = true
				nextPath := append([]Edge{}, curr.path...)
				nextPath = append(nextPath, edge)
				queue = append(queue, node{format: edge.To, path: nextPath})
			}
		}
	}
	return nil
}

func executeRoute(src, dst string, route []Edge) error {
	currentInput := src
	for i, step := range route {
		var stepOutput string
		if i == len(route)-1 {
			stepOutput = dst
		} else {
			tmp, err := os.CreateTemp("", fmt.Sprintf("Convert-*.%s", step.To))
			if err != nil {
				return err
			}
			stepOutput = tmp.Name()
			tmp.Close()
			defer os.Remove(stepOutput)
		}

		fmt.Printf("Step %d/%d: %s -> %s\n", i+1, len(route), step.From, step.To)
		if err := step.Run(currentInput, stepOutput); err != nil {
			return err
		}
		currentInput = stepOutput
	}
	return nil
}

func runFFmpeg(src, dst string) error {
	return exec.Command("ffmpeg", "-y", "-i", src, dst).Run()
}

func runPandoc(src, dst string) error {
	return exec.Command("pandoc", src, "-o", dst).Run()
}

func copyMock(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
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
