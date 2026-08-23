package executor

import (
	"testing"

	"aurora-campaign-coordinator/internal/campaign"
)

func TestContractRejectsReorderedResults(t *testing.T) {
	plan := []campaign.ObservationSegment{
		{Sequence: 1, TargetName: "vega", Band: "g", ExposureSeconds: 10},
		{Sequence: 2, TargetName: "sirius", Band: "r", ExposureSeconds: 10},
	}
	contract := NewContract(plan, 2)
	results := []campaign.RunResult{
		{Sequence: 1, TargetName: "sirius", Status: "success"},
		{Sequence: 2, TargetName: "vega", Status: "success"},
	}
	if err := contract.Verify(results); err == nil {
		t.Fatal("Verify accepted results in a different order from the plan")
	}
}
