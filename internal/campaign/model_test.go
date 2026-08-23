package campaign

import "testing"

func TestCampaignTransitionAndTargetValidation(t *testing.T) {
	r := NewRepository()
	c := r.Create("demo")
	if err := c.AddTarget(Target{Name: "x", RightAscension: 10, Declination: 10, Priority: 1, ExposureSeconds: 10, Band: "g"}); err != nil {
		t.Fatal(err)
	}
	if err := c.AddTarget(Target{Name: "x", RightAscension: 10, Declination: 10, Priority: 1, ExposureSeconds: 10, Band: "g"}); err == nil {
		t.Fatal("duplicate target accepted")
	}
}
