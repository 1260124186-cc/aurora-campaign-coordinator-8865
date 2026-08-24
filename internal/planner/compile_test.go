package planner

import (
	"aurora-campaign-coordinator/internal/campaign"
	"testing"
)

func TestCompileOrdersByPriority(t *testing.T) {
	c := campaign.NewRepository().Create("x")
	_ = c.AddTarget(campaign.Target{Name: "a", RightAscension: 10, Declination: 35, Priority: 2, ExposureSeconds: 10, Band: "g"})
	_ = c.AddTarget(campaign.Target{Name: "b", RightAscension: 20, Declination: 36, Priority: 1, ExposureSeconds: 10, Band: "r"})
	p, e := Compile(c, Request{Profile: campaign.DefaultProfile(), Latitude: 35})
	if e != nil || p.Segments[0].TargetName != "b" {
		t.Fatalf("bad plan %#v %v", p, e)
	}
}
