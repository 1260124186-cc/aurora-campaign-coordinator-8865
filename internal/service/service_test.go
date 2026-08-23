package service

import "testing"
import "aurora-campaign-coordinator/internal/campaign"

func TestDemoLifecycle(t *testing.T) {
	s := New(campaign.NewRepository())
	c, d, e := s.DemoExecuteSeal()
	if e != nil || c.Status != campaign.Sealed || d == "" {
		t.Fatal(c, d, e)
	}
}
