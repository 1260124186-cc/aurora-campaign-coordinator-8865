package campaign

import "testing"

func TestFinishExecutionKeepsFailedCampaignOutOfCompletedState(t *testing.T) {
	c := &Campaign{ID: "cmp-state", Status: Draft}
	plan := []ObservationSegment{{Sequence: 1, TargetName: "vega", Band: "g", ExposureSeconds: 20}}
	if err := c.SetPlan(plan); err != nil {
		t.Fatal(err)
	}
	if err := c.BeginExecution(); err != nil {
		t.Fatal(err)
	}
	if err := c.FinishExecution([]RunResult{{Sequence: 1, TargetName: "vega", Status: "failed", Error: "detector offline"}}); err == nil {
		t.Fatal("expected failed run to be rejected")
	}
	if c.Status != Running {
		t.Fatalf("failed execution advanced to %s", c.Status)
	}
}
