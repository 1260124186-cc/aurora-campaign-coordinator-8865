package service

import (
	"aurora-campaign-coordinator/internal/campaign"
	"aurora-campaign-coordinator/internal/planner"
	"math"
	"testing"
)

func TestReportReadinessUsesObservatoryLatitude(t *testing.T) {
	svc := New(campaign.NewRepository())
	c, err := svc.Create("report latitude")
	if err != nil {
		t.Fatal(err)
	}
	targets := []campaign.Target{
		{Name: "vega", RightAscension: 279.2, Declination: 38.7, Priority: 1, ExposureSeconds: 120, Band: "g"},
		{Name: "rigel", RightAscension: 78.6, Declination: -8.2, Priority: 2, ExposureSeconds: 180, Band: "r"},
	}
	for _, target := range targets {
		if _, err = svc.AddTarget(c.ID, target); err != nil {
			t.Fatal(err)
		}
	}
	configuredLatitude := svc.latitude
	report, err := svc.BuildReport(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if svc.latitude != configuredLatitude {
		t.Fatalf("report generation contaminated service latitude: got %.2f, want %.2f", svc.latitude, configuredLatitude)
	}

	profile := svc.profile
	budget := planner.CalculateBudget(targets, profile)
	scores := planner.ScoreAll(targets, configuredLatitude)
	quality := planner.MeanScore(scores)
	capacity := float64(maxInt(budget.Remaining, 0)) / float64(profile.NightCapacitySeconds)
	want := math.Round((quality*0.45+capacity*0.2+0.25*0.35)*1000) / 1000
	if report.ReadinessScore != want {
		t.Fatalf("readiness = %.3f, want %.3f using observatory latitude %.2f", report.ReadinessScore, want, configuredLatitude)
	}
}
