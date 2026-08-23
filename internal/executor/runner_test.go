package executor

import (
	"aurora-campaign-coordinator/internal/campaign"
	"context"
	"testing"
)

func TestRunnerCompletesSegments(t *testing.T) {
	r := NewRunner(2)
	out := r.Execute(context.Background(), []campaign.ObservationSegment{{Sequence: 1, TargetName: "x"}, {Sequence: 2, TargetName: "y"}})
	if !AllSucceeded(out) {
		t.Fatalf("unexpected %#v", out)
	}
}
