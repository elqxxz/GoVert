package main

import "sort"

type Edge struct {
	From string
	To   string
	Run  func(src, dst string) error
}

func getReachableFormats(start string, edges []Edge) []string {
	visited := map[string]bool{start: true}
	queue := []string{start}
	var result []string

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, edge := range edges {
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

func findConversionRoute(start, target string, edges []Edge) []Edge {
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

		for _, edge := range edges {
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
