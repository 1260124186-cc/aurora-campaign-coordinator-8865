package archive

import (
	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/executor"
	"testing"
)

func TestBuildArchive(t *testing.T) {
	c := campaign.NewRepository().Create("x")
	c.Status = campaign.Completed
	c.Plan = []campaign.ObservationSegment{{Sequence: 1, TargetName: "x"}}
	c.Runs = []campaign.RunResult{{Sequence: 1, TargetName: "x", Status: "success"}}
	a, e := Build(c, executor.Summarize(c.Runs))
	if e != nil || a.Digest == "" {
		t.Fatal(a, e)
	}
}
