package archive

import (
	"testing"
	"time"

	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/executor"
)

func TestBuildRejectsFailedExecutionArtifact(t *testing.T) {
	c := &campaign.Campaign{
		ID:     "cmp-archive",
		Status: campaign.Completed,
		Runs:   []campaign.RunResult{{Sequence: 1, TargetName: "vega", Status: "failed", Error: "detector offline"}},
	}
	_, err := Build(c, executor.Summary{Total: 1, Failed: 1, Digests: []string{""}})
	if err == nil {
		t.Fatal("expected failed runs to be rejected by archive builder")
	}
}

func TestIndexUsesCampaignIdentityForRetries(t *testing.T) {
	index := NewIndex()
	first := Artifact{CampaignID: "cmp-retry", Digest: "a", CreatedAt: time.Unix(10, 0).UTC(), Runs: 1}
	second := first
	second.CreatedAt = first.CreatedAt.Add(time.Second)
	index.Add(first)
	index.Add(second)
	if got := index.Count(); got != 1 {
		t.Fatalf("expected one retained campaign entry after retry, got %d", got)
	}
}
