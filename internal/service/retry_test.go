package service

import (
	"testing"

	"aurora-campaign-coordinator/internal/campaign"
)

func TestFailedExecutionLeavesCampaignRetryable(t *testing.T) {
	svc := New(campaign.NewRepository())
	c, err := svc.Create("calibration recovery")
	if err != nil {
		t.Fatal(err)
	}
	targets := []campaign.Target{
		{Name: "ultraviolet-field", RightAscension: 12, Declination: 20, Priority: 1, ExposureSeconds: 10, Band: "u"},
		{Name: "reference-star", RightAscension: 24, Declination: 25, Priority: 2, ExposureSeconds: 10, Band: "g"},
	}
	for _, target := range targets {
		if _, err := svc.AddTarget(c.ID, target); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.Compile(c.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Execute(c.ID); err == nil {
		t.Fatal("expected the instrument failure")
	}
	got, ok := svc.Get(c.ID)
	if !ok {
		t.Fatal("campaign disappeared")
	}
	if got.Status != campaign.Compiled {
		t.Fatalf("campaign status after failed execution = %s, want compiled for retry", got.Status)
	}
	if len(got.Runs) != 0 {
		t.Fatalf("failed run ledger was retained: %#v", got.Runs)
	}
}

func TestCreateStartsInDraft(t *testing.T) {
	svc := New(campaign.NewRepository())
	c, err := svc.Create("draft lifecycle")
	if err != nil {
		t.Fatal(err)
	}
	if c.Status != campaign.Draft {
		t.Fatalf("new campaign status = %s, want draft", c.Status)
	}
}
