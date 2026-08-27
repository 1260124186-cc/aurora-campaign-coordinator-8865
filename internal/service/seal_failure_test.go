package service

import (
	"sync"
	"testing"

	"aurora-campaign-coordinator/internal/campaign"
)

func failedCompletedCampaign(t *testing.T, svc *Service) *campaign.Campaign {
	t.Helper()
	c, err := svc.Create("failed archive")
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.repo.Update(c.ID, func(current *campaign.Campaign) error {
		current.Status = campaign.Completed
		current.Plan = []campaign.ObservationSegment{{Sequence: 1, TargetName: "vega", Band: "g", ExposureSeconds: 20}}
		current.Runs = []campaign.RunResult{{Sequence: 1, TargetName: "vega", Status: "failed", Error: "detector offline"}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestSealPropagatesFailedExecution(t *testing.T) {
	svc := New(campaign.NewRepository())
	c := failedCompletedCampaign(t, svc)
	_, _, err := svc.Seal(c.ID)
	if err == nil {
		t.Fatal("expected failed execution to remain a seal error")
	}
	stored, ok := svc.Get(c.ID)
	if !ok {
		t.Fatal("campaign disappeared")
	}
	if stored.Status != campaign.Completed {
		t.Fatalf("failed campaign advanced to %s", stored.Status)
	}
	if svc.archiveIndex.Count() != 0 {
		t.Fatalf("failed campaign published %d archive entries", svc.archiveIndex.Count())
	}
}

func TestConcurrentSealPublishesOnlyCommittedArchive(t *testing.T) {
	svc := New(campaign.NewRepository())
	c, err := svc.Create("concurrent seal")
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.repo.Update(c.ID, func(current *campaign.Campaign) error {
		current.Status = campaign.Completed
		current.Plan = []campaign.ObservationSegment{{Sequence: 1, TargetName: "vega", Band: "g", ExposureSeconds: 20}}
		current.Runs = []campaign.RunResult{{Sequence: 1, TargetName: "vega", Status: "success", ArtifactDigest: "digest"}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, callErr := svc.Seal(c.ID)
			results <- callErr
		}()
	}
	wg.Wait()
	close(results)
	var successes, failures int
	for callErr := range results {
		if callErr == nil {
			successes++
		} else {
			failures++
		}
	}
	if successes != 1 || failures != 1 {
		t.Fatalf("expected one committed seal and one rejected retry, successes=%d failures=%d", successes, failures)
	}
	if got := svc.archiveIndex.Count(); got != 1 {
		t.Fatalf("expected one archive resource for one committed seal, got %d", got)
	}
}
