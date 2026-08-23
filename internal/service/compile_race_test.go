package service

import (
	"testing"

	"aurora-campaign-coordinator/internal/campaign"
)

func TestCompileRejectsStalePlanAfterTargetChange(t *testing.T) {
	t.Parallel()
	svc := New(campaign.NewRepository())
	c, err := svc.Create("snapshot consistency")
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []campaign.Target{
		{Name: "alpha", RightAscension: 10, Declination: 20, Priority: 1, ExposureSeconds: 10, Band: "g"},
		{Name: "beta", RightAscension: 20, Declination: 25, Priority: 2, ExposureSeconds: 10, Band: "r"},
	} {
		if _, err := svc.AddTarget(c.ID, target); err != nil {
			t.Fatal(err)
		}
	}
	read := make(chan struct{})
	release := make(chan struct{})
	svc.compileSnapshotHook = func() { close(read); <-release }
	compiled := make(chan error, 1)
	go func() { _, err := svc.Compile(c.ID, false); compiled <- err }()
	<-read
	if _, err := svc.AddTarget(c.ID, campaign.Target{Name: "gamma", RightAscension: 30, Declination: 30, Priority: 3, ExposureSeconds: 10, Band: "i"}); err != nil {
		t.Fatal(err)
	}
	close(release)
	if err := <-compiled; err == nil {
		t.Fatal("stale compilation unexpectedly succeeded")
	}
	final, ok := svc.Get(c.ID)
	if !ok {
		t.Fatal("campaign disappeared")
	}
	if final.Status != campaign.Draft {
		t.Fatalf("status = %s, want draft", final.Status)
	}
	if len(final.Targets) != 3 {
		t.Fatalf("targets = %d, want 3", len(final.Targets))
	}
	if len(final.Plan) != 0 {
		t.Fatalf("stale plan was committed: %#v", final.Plan)
	}
}

func TestAddingTargetAdvancesCampaignVersion(t *testing.T) {
	t.Parallel()
	svc := New(campaign.NewRepository())
	c, err := svc.Create("version lifecycle")
	if err != nil {
		t.Fatal(err)
	}
	initial := c.Version
	updated, err := svc.AddTarget(c.ID, campaign.Target{Name: "delta", RightAscension: 40, Declination: 35, Priority: 1, ExposureSeconds: 10, Band: "g"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Version <= initial {
		t.Fatalf("version after target addition = %d, want greater than %d", updated.Version, initial)
	}
}
