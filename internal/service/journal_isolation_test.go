package service

import (
	"testing"

	"aurora-campaign-coordinator/internal/campaign"
)

func TestSeparateCampaignExecutionsDoNotReuseObservationLedger(t *testing.T) {
	t.Parallel()
	svc := New(campaign.NewRepository())

	first := compileCampaign(t, svc, "first window", []campaign.Target{
		{Name: "vega", RightAscension: 279.2347, Declination: 38.7837, Priority: 1, ExposureSeconds: 20, Band: "g"},
		{Name: "sirius", RightAscension: 101.2872, Declination: -16.7161, Priority: 2, ExposureSeconds: 30, Band: "r"},
	})
	if _, err := svc.Execute(first.ID); err != nil {
		t.Fatalf("execute first campaign: %v", err)
	}
	if _, _, err := svc.Seal(first.ID); err != nil {
		t.Fatalf("seal first campaign: %v", err)
	}

	second := compileCampaign(t, svc, "second window", []campaign.Target{
		{Name: "altair", RightAscension: 297.6958, Declination: 8.8683, Priority: 1, ExposureSeconds: 25, Band: "r"},
		{Name: "deneb", RightAscension: 310.3579, Declination: 45.2803, Priority: 2, ExposureSeconds: 35, Band: "g"},
	})
	if _, err := svc.Execute(second.ID); err != nil {
		t.Fatalf("execute second campaign: %v", err)
	}

	got, ok := svc.Get(second.ID)
	if !ok {
		t.Fatal("second campaign disappeared")
	}
	if len(got.Runs) != len(got.Plan) {
		t.Fatalf("run count = %d, want %d", len(got.Runs), len(got.Plan))
	}
	for index, run := range got.Runs {
		if run.TargetName != got.Plan[index].TargetName {
			t.Fatalf("second campaign reused a prior execution result: run %d has target %q, want %q", index+1, run.TargetName, got.Plan[index].TargetName)
		}
	}
	if _, _, err := svc.Seal(second.ID); err != nil {
		t.Fatalf("seal second campaign: %v", err)
	}
}

func TestSingleCampaignExecutionProducesSealCompatibleLedger(t *testing.T) {
	t.Parallel()
	svc := New(campaign.NewRepository())
	c := compileCampaign(t, svc, "isolated window", []campaign.Target{
		{Name: "arcturus", RightAscension: 213.9153, Declination: 19.1824, Priority: 1, ExposureSeconds: 20, Band: "g"},
		{Name: "capella", RightAscension: 79.1723, Declination: 45.9979, Priority: 2, ExposureSeconds: 20, Band: "r"},
	})
	if _, err := svc.Execute(c.ID); err != nil {
		t.Fatalf("execute campaign: %v", err)
	}
	if _, _, err := svc.Seal(c.ID); err != nil {
		t.Fatalf("seal campaign: %v", err)
	}
}

func compileCampaign(t *testing.T, svc *Service, title string, targets []campaign.Target) *campaign.Campaign {
	t.Helper()
	c, err := svc.Create(title)
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	for _, target := range targets {
		if _, err := svc.AddTarget(c.ID, target); err != nil {
			t.Fatalf("add target %q: %v", target.Name, err)
		}
	}
	c, err = svc.Compile(c.ID, false)
	if err != nil {
		t.Fatalf("compile campaign: %v", err)
	}
	return c
}
