package planner

import "sort"

type Action struct {
	Kind     string
	Resource string
}

// Plan returns deterministic actions that would reconcile observed values to desired values.
func Plan(desired, observed map[string]string) []Action {
	actions := make([]Action, 0)
	for name, value := range desired {
		current, exists := observed[name]
		switch {
		case !exists:
			actions = append(actions, Action{Kind: "create", Resource: name})
		case current != value:
			actions = append(actions, Action{Kind: "update", Resource: name})
		}
	}
	for name := range observed {
		if _, exists := desired[name]; !exists {
			actions = append(actions, Action{Kind: "delete", Resource: name})
		}
	}
	sort.Slice(actions, func(i, j int) bool {
		if actions[i].Resource == actions[j].Resource {
			return actions[i].Kind < actions[j].Kind
		}
		return actions[i].Resource < actions[j].Resource
	})
	return actions
}
