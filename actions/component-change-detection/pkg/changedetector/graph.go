package changedetector

import (
	"fmt"
	"slices"
	"strings"
)

// ValidateNoCycles returns an error if either build dependencies or combined
// build+test dependencies form a cycle.
func ValidateNoCycles(config *Config) error {
	if err := checkDependencyCycles(config, false); err != nil {
		return err
	}
	return checkDependencyCycles(config, true)
}

func checkDependencyCycles(config *Config, includeTestDeps bool) error {
	nodes := make([]string, 0, len(config.Components))
	for name := range config.Components {
		nodes = append(nodes, name)
	}
	slices.Sort(nodes)

	visited := make(map[string]bool, len(nodes))
	recStack := make(map[string]bool, len(nodes))

	for _, node := range nodes {
		if !visited[node] {
			if cycle := findCycle(node, config, visited, recStack, includeTestDeps); cycle != nil {
				return fmt.Errorf("circular dependency detected: %s", strings.Join(cycle, " -> "))
			}
		}
	}
	return nil
}

func findCycle(
	node string,
	config *Config,
	visited map[string]bool,
	recStack map[string]bool,
	includeTestDeps bool,
) []string {
	visited[node] = true
	recStack[node] = true

	if comp, exists := config.Components[node]; exists {
		deps := comp.Dependencies
		if includeTestDeps && len(comp.TestDependencies) > 0 {
			combined := make([]string, 0, len(comp.Dependencies)+len(comp.TestDependencies))
			combined = append(combined, comp.Dependencies...)
			combined = append(combined, comp.TestDependencies...)
			deps = combined
		}
		for _, dep := range deps {
			if !visited[dep] {
				if cycle := findCycle(dep, config, visited, recStack, includeTestDeps); cycle != nil {
					return append([]string{node}, cycle...)
				}
			} else if recStack[dep] {
				return []string{node, dep}
			}
		}
	}

	recStack[node] = false
	return nil
}
