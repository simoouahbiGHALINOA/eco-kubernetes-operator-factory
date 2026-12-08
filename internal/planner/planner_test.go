package planner

import (
	"reflect"
	"testing"
)

func TestPlanCreatesUpdatesAndDeletesDeterministically(t *testing.T) {
	got := Plan(
		map[string]string{"api": "v2", "worker": "v1"},
		map[string]string{"api": "v1", "legacy": "v1"},
	)
	want := []Action{
		{Kind: "update", Resource: "api"},
		{Kind: "delete", Resource: "legacy"},
		{Kind: "create", Resource: "worker"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Plan() = %#v, want %#v", got, want)
	}
}

func TestPlanNoChanges(t *testing.T) {
	if got := Plan(map[string]string{"api": "v1"}, map[string]string{"api": "v1"}); len(got) != 0 {
		t.Fatalf("Plan() = %#v, want no actions", got)
	}
}
