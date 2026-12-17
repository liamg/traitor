package cleanup

import (
	"fmt"
	"testing"

	"github.com/liamg/traitor/pkg/logger"
)

func TestRunReverseOrderOnce(t *testing.T) {
	r := New(logger.New().Silenced())

	var order []int
	r.Add("first", func() error { order = append(order, 1); return nil })
	r.Add("second", func() error { order = append(order, 2); return nil })
	r.Add("third", func() error { order = append(order, 3); return nil })

	r.Run()
	r.Run() // second call must be a no-op

	if fmt.Sprint(order) != fmt.Sprint([]int{3, 2, 1}) {
		t.Fatalf("expected reverse order [3 2 1], got %v", order)
	}
}

func TestFailingStepDoesNotStopOthers(t *testing.T) {
	r := New(logger.New().Silenced())

	ran := 0
	r.Add("ok one", func() error { ran++; return nil })
	r.Add("fails", func() error { return fmt.Errorf("boom") })
	r.Add("ok two", func() error { ran++; return nil })

	r.Run()

	if ran != 2 {
		t.Fatalf("expected both ok steps to run despite the failure, got %d", ran)
	}
}
