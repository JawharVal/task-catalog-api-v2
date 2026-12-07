package generic

import (
	"reflect"
	"task-catalog-api/internal/model"
	"testing"
)

func TestFilterInts(t *testing.T) {
	if got := Filter([]int{1, 2, 3, 4}, func(x int) bool { return x%2 == 0 }); !reflect.DeepEqual(got, []int{2, 4}) {
		t.Fatal(got)
	}
}
func TestFilterStrings(t *testing.T) {
	if got := Filter([]string{"a", "bb", "ccc"}, func(x string) bool { return len(x) > 1 }); !reflect.DeepEqual(got, []string{"bb", "ccc"}) {
		t.Fatal(got)
	}
}
func TestFilterTasks(t *testing.T) {
	if got := Filter([]model.Task{{ID: 1, Status: "new"}, {ID: 2, Status: "done"}}, func(x model.Task) bool { return x.Status == "done" }); len(got) != 1 || got[0].ID != 2 {
		t.Fatal(got)
	}
}
