package planner

import (
	"aurora-campaign-coordinator/internal/campaign"
	"testing"
)

func TestCrossCampaignPlansDoNotReuseState(t *testing.T) {
	repo := campaign.NewRepository()
	first := repo.Create("first")
	_ = first.AddTarget(campaign.Target{Name: "vega", RightAscension: 10, Declination: 20, Priority: 1, ExposureSeconds: 30, Band: "g"})
	_ = first.AddTarget(campaign.Target{Name: "altair", RightAscension: 15, Declination: 21, Priority: 2, ExposureSeconds: 35, Band: "g"})
	second := repo.Create("second")
	_ = second.AddTarget(campaign.Target{Name: "sirius", RightAscension: 20, Declination: 25, Priority: 1, ExposureSeconds: 45, Band: "r"})
	_ = second.AddTarget(campaign.Target{Name: "rigel", RightAscension: 25, Declination: 26, Priority: 2, ExposureSeconds: 50, Band: "i"})

	if _, err := Compile(first, Request{Profile: campaign.DefaultProfile(), Latitude: 35, MoonAvoidance: true}); err != nil {
		t.Fatal(err)
	}
	plan, err := Compile(second, Request{Profile: campaign.DefaultProfile(), Latitude: 35, MoonAvoidance: true})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, segment := range plan.Segments {
		seen[segment.TargetName] = true
	}
	if len(plan.Segments) != 2 || !seen["sirius"] || !seen["rigel"] {
		t.Fatalf("plan reused another campaign snapshot: %#v", plan.Segments)
	}
}
