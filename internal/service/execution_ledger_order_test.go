package service

import (
	"testing"

	"aurora-campaign-coordinator/internal/campaign"
)

func TestExecutionLedgerPreservesPlanOrder(t *testing.T) {
	t.Parallel()
	repo := campaign.NewRepository()
	svc := New(repo)
	created := repo.Create("ordered night run")
	plan := []campaign.ObservationSegment{
		{Sequence: 2, TargetName: "slow-target", Band: "g", ExposureSeconds: 10},
		{Sequence: 1, TargetName: "fast-target", Band: "r", ExposureSeconds: 10},
	}
	if _, err := repo.Update(created.ID, func(current *campaign.Campaign) error {
		return current.SetPlan(plan)
	}); err != nil {
		t.Fatalf("set execution plan: %v", err)
	}

	executed, err := svc.Execute(created.ID)
	if err != nil {
		t.Fatalf("execute campaign: %v", err)
	}
	if len(executed.Runs) != len(plan) {
		t.Fatalf("got %d runs, want %d", len(executed.Runs), len(plan))
	}
	for i := range plan {
		if executed.Runs[i].TargetName != plan[i].TargetName || executed.Runs[i].Sequence != plan[i].Sequence {
			t.Fatalf("run %d = %#v, want plan segment %#v", i, executed.Runs[i], plan[i])
		}
	}
}
