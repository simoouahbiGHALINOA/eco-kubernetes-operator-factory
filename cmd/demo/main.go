package main

import (
	"fmt"

	"github.com/simoouahbiGHALINOA/eco-kubernetes-operator-factory/internal/planner"
)

func main() {
	actions := planner.Plan(
		map[string]string{"api": "v2", "worker": "v1"},
		map[string]string{"api": "v1", "legacy": "v1"},
	)
	for _, action := range actions {
		fmt.Printf("%s %s\n", action.Kind, action.Resource)
	}
}
