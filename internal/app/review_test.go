package app

import (
	"context"
	"slices"
	"testing"
)

// The person stops while the second of three drives runs. The third must not begin, even though
// its own stop has not arrived yet.
func TestStoppingOneDriveEndsTheRow(t *testing.T) {
	turns, stops := make([]context.Context, 3), make([]context.CancelFunc, 3)
	for i := range turns {
		turns[i], stops[i] = context.WithCancel(context.Background())
		defer stops[i]()
	}
	var done []int
	inTurn(turns, func(i int) {
		done = append(done, i)
		if i == 1 {
			stops[1]()
		}
	})
	if !slices.Equal(done, []int{0, 1}) {
		t.Fatalf("these drives were looked at: %v", done)
	}
}

func TestTheSameQuestionOnlyCountsOnce(t *testing.T) {
	s := &Service{}
	s.asked.Store(7)
	// Without this, it would go on to the engine, which is not there.
	if err := s.Review([]string{`C:\`}, "", 7); err != nil {
		t.Error(err)
	}
}
