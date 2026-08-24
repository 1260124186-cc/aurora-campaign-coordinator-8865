package service

import (
	"aurora-campaign-coordinator/internal/campaign"
	"testing"
)

func campaignWithSingleTarget(t *testing.T, svc *Service, title, name string, ra float64) *campaign.Campaign {
	t.Helper()
	created, err := svc.Create(title)
	if err != nil {
		t.Fatalf("create %s: %v", title, err)
	}
	for index, target := range []campaign.Target{
		{Name: name, RightAscension: ra, Declination: 35, Priority: 1, ExposureSeconds: 5, Band: "r"},
		{Name: name + "-guide", RightAscension: ra + 2, Declination: 36, Priority: 2, ExposureSeconds: 5, Band: "g"},
	} {
		if _, err := svc.AddTarget(created.ID, target); err != nil {
			t.Fatalf("add target %d for %s: %v", index, title, err)
		}
	}
	return created
}

func TestCompileKeepsPlansIndependentAcrossCampaigns(t *testing.T) {
	svc := New(campaign.NewRepository())
	first := campaignWithSingleTarget(t, svc, "northern field", "vega", 20)
	second := campaignWithSingleTarget(t, svc, "southern field", "sirius", 40)
	if _, err := svc.Compile(first.ID, false); err != nil {
		t.Fatalf("compile first: %v", err)
	}
	compiled, err := svc.Compile(second.ID, false)
	if err != nil {
		t.Fatalf("compile second: %v", err)
	}
	if len(compiled.Plan) != 2 {
		t.Fatalf("second campaign has %d observation segments: %#v", len(compiled.Plan), compiled.Plan)
	}
	if compiled.Plan[0].TargetName != "sirius" {
		t.Fatalf("second campaign plan uses %q, want sirius", compiled.Plan[0].TargetName)
	}
}

func TestExecuteUsesTheCampaignsOwnCompiledPlan(t *testing.T) {
	svc := New(campaign.NewRepository())
	first := campaignWithSingleTarget(t, svc, "first run", "altair", 80)
	second := campaignWithSingleTarget(t, svc, "second run", "deneb", 100)
	if _, err := svc.Compile(first.ID, false); err != nil {
		t.Fatalf("compile first: %v", err)
	}
	if _, err := svc.Compile(second.ID, false); err != nil {
		t.Fatalf("compile second: %v", err)
	}
	executed, err := svc.Execute(first.ID)
	if err != nil {
		t.Fatalf("execute first: %v", err)
	}
	if len(executed.Runs) != 2 {
		t.Fatalf("first campaign has %d runs, want 2: %#v", len(executed.Runs), executed.Runs)
	}
	if executed.Runs[0].TargetName != "altair" {
		t.Fatalf("first campaign ran %q, want altair", executed.Runs[0].TargetName)
	}
}
